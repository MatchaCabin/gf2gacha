package logic

import (
	"fmt"
	"gf2gacha/logger"
	"gf2gacha/model"
	"gf2gacha/preload"
	"github.com/pkg/errors"
	"time"
)

func GetPoolInfo(uid string, poolType int64) (model.Pool, error) {
	localRecordList, err := GetLocalRecord(uid, poolType, 0)
	if err != nil {
		return model.Pool{}, errors.WithStack(err)
	}

	pool := model.Pool{PoolType: poolType}
	//自选角色池、自选武器池和皮肤池各期之间不继承保底，需要按期分别计算已垫抽数和大保底，其他卡池共用同一个计数
	var pityKey int64
	storedCountMap := make(map[int64]int64)
	previousLoseMap := make(map[int64]bool)
	for _, storedRecord := range localRecordList {
		pool.GachaCount++
		if poolType == 6 || poolType == 7 || poolType == 9 {
			pityKey = storedRecord.PoolId
		}
		storedCountMap[pityKey]++
		//游戏更新后本地数据表可能还是旧的，查不到新卡池或新道具，此时统计结果不准确，需要提示用户
		item, hasItem := preload.ItemMap[storedRecord.ItemId]
		_, hasPool := preload.PoolEndTimeMap[storedRecord.PoolId]
		if !hasItem || !hasPool {
			pool.Outdated = true
		}
		itemRank := item.GetRank()
		//神秘箱和皮肤池中道具自身的等级与卡池中的等级不一致，以卡池中的为准
		if poolType == 8 || poolType == 9 {
			itemRank = preload.ItemRankMap[storedRecord.PoolId][storedRecord.ItemId]
		}
		if itemRank == 5 {
			if previousLoseMap[pityKey] {
				pool.GuaranteesCount++
			}
			//检测是否歪
			lose := isLose(storedRecord.PoolId, storedRecord.ItemId)
			if lose {
				pool.LoseCount++
			}
			previousLoseMap[pityKey] = lose

			pool.RecordList = append(pool.RecordList, model.DisplayRecord{
				Id:    storedRecord.ItemId,
				Name:  getItemName(storedRecord.ItemId),
				Lose:  lose,
				Count: storedCountMap[pityKey],
			})

			storedCountMap[pityKey] = 0
			pool.Rank5Count++
		} else if itemRank == 4 {
			pool.Rank4Count++
		} else if itemRank == 3 {
			pool.Rank3Count++
		} else {
			logger.Logger.Warnf("未知的物品Rank poolType:%d poolId:%d itemId:%d", poolType, storedRecord.PoolId, storedRecord.ItemId)
		}
	}

	//已垫抽数只看最近一期，自选池结束后保底作废
	pool.StoredCount = storedCountMap[pityKey]
	if poolType == 6 || poolType == 7 {
		if endTime := preload.PoolEndTimeMap[pityKey]; endTime != 0 && time.Now().Unix() > endTime {
			pool.StoredCount = 0
		}
	}

	return pool, nil
}

// getItemName 获取道具名称，本地数据表中查不到时返回带Id的占位名称
func getItemName(itemId int64) string {
	item, hasItem := preload.ItemMap[itemId]
	if !hasItem {
		return fmt.Sprintf("未知道具%d", itemId)
	}
	return preload.LangMap[item.GetName().GetId()]
}

// isLose 判断五星道具是否歪，没有Up信息的卡池视为不歪
func isLose(poolId, itemId int64) bool {
	if upItemId, hasUp := preload.UpItemMap[poolId]; hasUp {
		return upItemId != itemId
	}
	if optionalUpItemMap, hasUp := preload.OptionalUpItemMap[poolId]; hasUp {
		_, isUp := optionalUpItemMap[itemId]
		return !isUp
	}
	return false
}

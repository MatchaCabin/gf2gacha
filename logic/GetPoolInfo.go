package logic

import (
	"gf2gacha/logger"
	"gf2gacha/model"
	"gf2gacha/preload"
	"github.com/pkg/errors"
)

func GetPoolInfo(uid string, poolType int64) (model.Pool, error) {
	localRecordList, err := GetLocalRecord(uid, poolType, 0)
	if err != nil {
		return model.Pool{}, errors.WithStack(err)
	}

	pool := model.Pool{PoolType: poolType}
	var isPreviousLose bool
	//皮肤池各期之间不继承保底，需要按期分别计算已垫抽数，其他卡池共用同一个计数
	storedCountMap := make(map[int64]int64)
	for _, storedRecord := range localRecordList {
		pool.GachaCount++
		pool.StoredCount++
		var storedKey int64
		if poolType == 9 {
			storedKey = storedRecord.PoolId
		}
		storedCountMap[storedKey]++
		item := preload.ItemMap[storedRecord.ItemId]
		itemRank := item.Rank
		//神秘箱和皮肤池中道具自身的等级与卡池中的等级不一致，以卡池中的为准
		if poolType == 8 || poolType == 9 {
			itemRank = preload.ItemRankMap[storedRecord.PoolId][storedRecord.ItemId]
		}
		if itemRank == 5 {
			if isPreviousLose {
				pool.GuaranteesCount++
			}
			//检测是否歪
			var lose bool
			if upItemId, hasUp := preload.UpItemMap[storedRecord.PoolId]; hasUp && upItemId != storedRecord.ItemId {
				pool.LoseCount++
				lose = true
				isPreviousLose = true
			} else {
				isPreviousLose = false
			}

			pool.RecordList = append(pool.RecordList, model.DisplayRecord{
				Id:    item.Id,
				Name:  preload.LangMap[item.Name.Id],
				Lose:  lose,
				Count: storedCountMap[storedKey],
			})

			pool.StoredCount -= storedCountMap[storedKey]
			storedCountMap[storedKey] = 0
			pool.Rank5Count++
		} else if itemRank == 4 {
			pool.Rank4Count++
		} else if itemRank == 3 {
			pool.Rank3Count++
		} else {
			logger.Logger.Warnf("未知的物品Rank poolType:%d poolId:%d itemId:%d", poolType, storedRecord.PoolId, storedRecord.ItemId)
		}
	}

	return pool, nil
}

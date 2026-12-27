package preload

import (
	"gf2gacha/logger"
	"gf2gacha/pb"
	"gf2gacha/util"
	"path/filepath"
	"strconv"
	"strings"
)

var (
	LangMap     = make(map[int64]string)
	ItemMap     = make(map[int64]*pb.ItemDataUnit)
	UpItemMap   = make(map[int64]int64)
	ItemRankMap = make(map[int64]map[int64]int64)

	PoolTypeMap = make(map[int64]*pb.GachaTypeListDataUnit)

	// OptionalUpItemMap 自选池每期可自选的角色或武器，与常驻不重叠
	OptionalUpItemMap = make(map[int64]map[int64]struct{})
	// PoolEndTimeMap 卡池结束时间
	PoolEndTimeMap = make(map[int64]int64)

	DollNameMapping   = make(map[string]int64)
	WeaponNameMapping = make(map[string]int64)
)

func init() {
	//info, err := util.GetLogInfo()
	//if err != nil {
	//	logger.Logger.Panic(err)
	//}

	gameDataDir, err := util.GetGameDataDir()
	if err != nil {
		logger.Logger.Panic(err)
	}
	tableDir := filepath.Join(gameDataDir, "Table")

	var langCNData pb.LangPackageTableCnData
	err = util.GetTableData(tableDir, &langCNData)
	if err != nil {
		logger.Logger.Panic(err)
	}
	for i, unit := range langCNData.Units {
		LangMap[unit.Id] = langCNData.Units[i].Content
	}

	var itemData pb.ItemData
	err = util.GetTableData(tableDir, &itemData)
	if err != nil {
		logger.Logger.Panic(err)
	}
	for i, item := range itemData.Units {
		ItemMap[item.Id] = itemData.Units[i]
		switch item.Type {
		case 10:
			DollNameMapping[LangMap[item.Name.Id]] = item.Id
		case 20:
			WeaponNameMapping[LangMap[item.Name.Id]] = item.Id
		}
	}

	var gachaData pb.GachaData
	err = util.GetTableData(tableDir, &gachaData)
	if err != nil {
		logger.Logger.Panic(err)
	}
	for _, unit := range gachaData.Units {
		//等级为5在卡池中不一定算5星，比如神秘箱中的导体5/6，因此需要从卡池道具列表中提取等级
		ItemRankMap[unit.Id] = make(map[int64]int64)
		//提取人形,散爆这里居然有中文冒号你敢信
		rateDesGun := strings.ReplaceAll(unit.RateDesGun, "：", ":")
		rateDollStringGroupList := strings.Split(rateDesGun, ",")
		for _, rateDollStringGroup := range rateDollStringGroupList {
			var rank int64
			var dollStringGroup string
			switch {
			case strings.HasPrefix(rateDollStringGroup, "5:"):
				rank = 5
				dollStringGroup = strings.TrimPrefix(rateDollStringGroup, "5:")
			case strings.HasPrefix(rateDollStringGroup, "4:"):
				rank = 4
				dollStringGroup = strings.TrimPrefix(rateDollStringGroup, "4:")
			case strings.HasPrefix(rateDollStringGroup, "3:"):
				rank = 3
				dollStringGroup = strings.TrimPrefix(rateDollStringGroup, "3:")
			default:
				if rateDollStringGroup != "" {
					logger.Logger.Errorf("未知的人形掉落列表:%s", rateDollStringGroup)
				}
				continue
			}
			dollStringList := strings.Split(dollStringGroup, ":")
			for _, dollString := range dollStringList {
				dollId, err := strconv.ParseInt(dollString, 10, 64)
				if err != nil {
					logger.Logger.Panic(err)
				}
				ItemRankMap[unit.Id][dollId] = rank
			}
		}
		//提取武器,散爆这里居然有中文冒号你敢信
		rateDesWeapon := strings.ReplaceAll(unit.RateDesWeapon, "：", ":")
		rateWeaponStringGroupList := strings.Split(rateDesWeapon, ",")
		for _, rateWeaponStringGroup := range rateWeaponStringGroupList {
			var rank int64
			var weaponStringGroup string
			switch {
			case strings.HasPrefix(rateWeaponStringGroup, "5:"):
				rank = 5
				weaponStringGroup = strings.TrimPrefix(rateWeaponStringGroup, "5:")
			case strings.HasPrefix(rateWeaponStringGroup, "4:"):
				rank = 4
				weaponStringGroup = strings.TrimPrefix(rateWeaponStringGroup, "4:")
			case strings.HasPrefix(rateWeaponStringGroup, "3:"):
				rank = 3
				weaponStringGroup = strings.TrimPrefix(rateWeaponStringGroup, "3:")
			default:
				if rateWeaponStringGroup != "" {
					logger.Logger.Errorf("未知的道具等级列表:%s", rateWeaponStringGroup)
				}
				continue
			}
			weaponStringList := strings.Split(weaponStringGroup, ":")
			for _, weaponString := range weaponStringList {
				weaponId, err := strconv.ParseInt(weaponString, 10, 64)
				if err != nil {
					logger.Logger.Panic(err)
				}
				ItemRankMap[unit.Id][weaponId] = rank
			}
		}

		PoolEndTimeMap[unit.Id] = unit.EndTime

		//自选池不知道玩家选了哪个，但可自选的角色和武器都不是常驻，因此出的五星不在自选列表中就是歪
		if (unit.Type == 6 || unit.Type == 7) && len(unit.OptionalUpItem) > 0 {
			OptionalUpItemMap[unit.Id] = make(map[int64]struct{})
			for _, itemId := range unit.OptionalUpItem {
				OptionalUpItemMap[unit.Id][itemId] = struct{}{}
			}
		}

		//限定池需要提取upItem来分辨是否歪
		if unit.Type == 3 || unit.Type == 4 {
			var upItemGroupString string
			if unit.GunUpItem != "" {
				upItemGroupString = unit.GunUpItem
			} else {
				upItemGroupString = unit.WeaponUpItem
			}
			upItemGroupList := strings.Split(upItemGroupString, ",")
			for _, upItemGroup := range upItemGroupList {
				if strings.HasPrefix(upItemGroup, "5:") {
					upItemString := strings.TrimPrefix(upItemGroup, "5:")
					upItemId, err := strconv.ParseInt(upItemString, 10, 64)
					if err != nil {
						logger.Logger.Panic(err)
					}
					UpItemMap[unit.Id] = upItemId
					break
				}
			}
		}
	}

	//皮肤池的掉落列表不在GachaData中，需要从GachaClothesData中提取等级
	//旧版本客户端可能没有这张表，读取失败时不影响其他卡池
	var gachaClothesData pb.GachaClothesData
	err = util.GetTableData(tableDir, &gachaClothesData)
	if err != nil {
		logger.Logger.Errorf("读取皮肤池掉落列表失败:%v", err)
	}
	for _, unit := range gachaClothesData.Units {
		itemRankMap := make(map[int64]int64)
		parseRateDes(unit.RateDesClothes, itemRankMap)
		parseRateDes(unit.RateDesItem, itemRankMap)
		ItemRankMap[unit.Id] = itemRankMap
	}

	var gachaTypeListData pb.GachaTypeListData
	err = util.GetTableData(tableDir, &gachaTypeListData)
	for i, unit := range gachaTypeListData.Units {
		PoolTypeMap[unit.Id] = gachaTypeListData.Units[i]
	}
}

// parseRateDes 解析形如"5:id:id,4:id:id"的掉落列表，将道具等级写入itemRankMap
func parseRateDes(rateDes string, itemRankMap map[int64]int64) {
	rateDes = strings.ReplaceAll(rateDes, "：", ":")
	for _, group := range strings.Split(rateDes, ",") {
		if group == "" {
			continue
		}
		fieldList := strings.Split(group, ":")
		rank, err := strconv.ParseInt(fieldList[0], 10, 64)
		if err != nil || rank < 3 || rank > 5 {
			logger.Logger.Errorf("未知的掉落列表:%s", group)
			continue
		}
		for _, itemString := range fieldList[1:] {
			itemId, err := strconv.ParseInt(itemString, 10, 64)
			if err != nil {
				logger.Logger.Errorf("未知的掉落道具:%s", itemString)
				continue
			}
			itemRankMap[itemId] = rank
		}
	}
}

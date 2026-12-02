//
// *
// * AllBinary Open License Version 1
// * Copyright (c) 2011 AllBinary
// * 
// * By agreeing to this license you and any business entity you represent are
// * legally bound to the AllBinary Open License Version 1 legal agreement.
// * 
// * You may obtain the AllBinary Open License Version 1 legal agreement from
// * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// * 
// * Created By: Travis Berthelot
// *  
// 
// Generated Code Do Not Modify
// jpackage org.allbinary.game.media.graphics.geography.map.racetrack
// jclass PathFindingInfoFactory extends BasePathFindingInfoFactory
var PathFindingInfoFactory__sinit int64 = 0
var PathFindingInfoFactory__sv_instance int64 = 0
func PathFindingInfoFactory__sget_instance() int64 {
	PathFindingInfoFactory__clinit()
	return PathFindingInfoFactory__sv_instance
	return 0
}
func PathFindingInfoFactory__sset_instance(v int64) int64 {
	PathFindingInfoFactory__clinit()
	PathFindingInfoFactory__sv_instance = v
	return v
	return 0
}
func PathFindingInfoFactory__clinit() int64 {
	if (PathFindingInfoFactory__sinit != 0) {
		return 0
	}
	PathFindingInfoFactory__sinit = 1
	BasePathFindingInfoFactory__clinit()
	PathFindingInfoFactory__sv_instance = PathFindingInfoFactory__new_0()
	return 0
	return 0
}
func PathFindingInfoFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func PathFindingInfoFactory__s_getInstance_0() int64 {
	PathFindingInfoFactory__clinit()
	return PathFindingInfoFactory__sget_instance()
	return 0
	return 0
}
func PathFindingInfoFactory__init_0(this int64) int64 {
	BasePathFindingInfoFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	PathFindingInfoFactory__initFields(this)
	return 0
	return 0
}
func PathFindingInfoFactory__new_0() int64 {
	PathFindingInfoFactory__clinit()
	var this int64 = jnew(jcid_PathFindingInfoFactory, jsize_PathFindingInfoFactory)
	_ = this
	PathFindingInfoFactory__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func PathFindingInfoFactory__m_getInstancePathFindingInfo_2__pOA(this int64, p_geographicMapInterface int64, p_graphArray int64) int64 {
	var l_geographicMapInterface int64 = p_geographicMapInterface
	_ = l_geographicMapInterface
	var l_graphArray int64 = p_graphArray
	_ = l_graphArray
	var l_commonStrings int64 = CommonStrings__s_getInstance_0()
	_ = l_commonStrings
	if (jexc != 0) {
		return 0
	}
	PreLogUtil__s_put_3__hSOS(jgetf_START(l_commonStrings), this, jgetf_GET_INSTANCE(l_commonStrings))
	if (jexc != 0) {
		return 0
	}
	var l_pathFindingInfo int64 = PathFindingInfo__new_3(PathFindingNodeCostInfoFactoryBase__new_0(), BasicArrayListS__new_1(1), BasicArrayListS__new_1(1))
	_ = l_pathFindingInfo
	if (jexc != 0) {
		return 0
	}
	jm_init_0(RaceTrackRoadsGeographicMapCellHistoryFactory__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	jm_init_3__hOOA(this, l_geographicMapInterface, l_pathFindingInfo, l_graphArray)
	if (jexc != 0) {
		return 0
	}
	return l_pathFindingInfo
	return 0
	return 0
}


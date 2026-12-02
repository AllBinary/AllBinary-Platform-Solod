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
// jclass DynamicRaceTracksPathPrinter extends RaceTracksPathPrinter
// jfield DynamicRaceTracksPathPrinter logUtil
var DynamicRaceTracksPathPrinter__sinit int64 = 0
func DynamicRaceTracksPathPrinter__clinit() int64 {
	if (DynamicRaceTracksPathPrinter__sinit != 0) {
		return 0
	}
	DynamicRaceTracksPathPrinter__sinit = 1
	RaceTracksPathPrinter__clinit()
	return 0
	return 0
}
func DynamicRaceTracksPathPrinter__initFields(this int64) int64 {
	DynamicRaceTracksPathPrinter__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DynamicRaceTracksPathPrinter__init_0(this int64) int64 {
	RaceTracksPathPrinter__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return DynamicRaceTracksPathPrinter__initFields(this)
	return 0
}
func DynamicRaceTracksPathPrinter__new_0() int64 {
	DynamicRaceTracksPathPrinter__clinit()
	var this int64 = jnew(jcid_DynamicRaceTracksPathPrinter, jsize_DynamicRaceTracksPathPrinter)
	_ = this
	DynamicRaceTracksPathPrinter__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func DynamicRaceTracksPathPrinter__m_printAllPaths_3__pOOI(this int64, p_raceTrackGeographicMapInterfaceFactoryInterface int64, p_pathFindingInfo int64, p_size int64) int64 {
	var l_raceTrackGeographicMapInterfaceFactoryInterface int64 = p_raceTrackGeographicMapInterfaceFactoryInterface
	_ = l_raceTrackGeographicMapInterfaceFactoryInterface
	var l_pathFindingInfo int64 = p_pathFindingInfo
	_ = l_pathFindingInfo
	var l_size int64 = p_size
	_ = l_size
	for {
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N70585 bool = true
			_ = jfirst_N70585
			for {
				if (!jfirst_N70585) {
					l_index = ji((l_index + 1))
				}
				jfirst_N70585 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				var l_geographicMapInterface int64 = jm_getTrackInstance_1__hU(l_raceTrackGeographicMapInterfaceFactoryInterface, jm_getAt_1__hI(SmallIntegerSingletonFactory__s_getInstance_0(), l_index))
				_ = l_geographicMapInterface
				if (jexc != 0) {
					break
				}
				var l_list int64 = jm_createList_4__hOUOI(PathGenerator__s_getInstance_0(), l_geographicMapInterface, RaceTrackRoadsGeographicMapCellHistoryFactory__s_getInstance_0(), l_pathFindingInfo, 10)
				_ = l_list
				if (jexc != 0) {
					break
				}
				jr_println(jr_concat(jr_literal(&jls_e22744aaffc1, "Track "), jr_strOfLong(l_index)))
				if (jexc != 0) {
					break
				}
				jm_printPaths_1__hO(this, l_list)
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_commonStrings int64 = CommonStrings__s_getInstance_0()
		_ = l_commonStrings
		if (jexc != 0) {
			return 0
		}
		jm_put_4__hSOSU(DynamicRaceTracksPathPrinter__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_PROCESS(l_commonStrings), l_e)
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_e22744aaffc1 int64 = 0


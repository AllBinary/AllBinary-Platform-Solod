//
// AllBinary Open License Version 1
// Copyright (c) 2011 AllBinary
// 
// By agreeing to this license you and any business entity you represent are
// legally bound to the AllBinary Open License Version 1 legal agreement.
// 
// You may obtain the AllBinary Open License Version 1 legal agreement from
// AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// 
// Created By: Travis Berthelot
//  
// Generated Code Do Not Modify
// jpackage org.allbinary.media.graphics.geography.map.racetrack

// jclass BasicGeographicMapFactory extends Object
var BasicGeographicMapFactory__sinit int64 = 0
func BasicGeographicMapFactory__clinit() int64 {
    if (BasicGeographicMapFactory__sinit != 0) {
        return 0
    }
    BasicGeographicMapFactory__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func BasicGeographicMapFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func BasicGeographicMapFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return BasicGeographicMapFactory__initFields(this)
    return 0
}
func BasicGeographicMapFactory__new_0() int64 {
    BasicGeographicMapFactory__clinit()
    var this int64 = jnew(jcid_BasicGeographicMapFactory, jsize_BasicGeographicMapFactory)
    _ = this
    BasicGeographicMapFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicGeographicMapFactory__m_getInstance_5__pOOOOO(this int64, p_raceTrackInfo int64, p_raceTrackData int64, p_tiledLayerFactoryInterface int64, p_geographicMapCellPositionFactoryInterface int64, p_geographicMapCellTypeFactory int64) int64 {
    var l_raceTrackInfo int64 = p_raceTrackInfo
    _ = l_raceTrackInfo
    var l_raceTrackData int64 = p_raceTrackData
    _ = l_raceTrackData
    var l_tiledLayerFactoryInterface int64 = p_tiledLayerFactoryInterface
    _ = l_tiledLayerFactoryInterface
    var l_geographicMapCellPositionFactoryInterface int64 = p_geographicMapCellPositionFactoryInterface
    _ = l_geographicMapCellPositionFactoryInterface
    var l_geographicMapCellTypeFactory int64 = p_geographicMapCellTypeFactory
    _ = l_geographicMapCellTypeFactory
        return BasicGeographicMap__new_9(jm_getAt_1__hI(SmallIntegerSingletonFactory__s_getInstance_0(), ji(ji(jm_intValue_0(jm_getId_0(l_raceTrackInfo)) + 100) + 1)), jm_getName_0(l_raceTrackInfo), jm_getCellTypeIdToGeographicMapCellTypeArray_0(l_raceTrackData), jm_getMiniInstance_1__hO__xRaceTrackData(l_tiledLayerFactoryInterface, l_raceTrackData), jgetf_CLEAR_COLOR(BasicColorFactory__s_getInstance_0()), jgetf_CLEAR_COLOR(BasicColorFactory__s_getInstance_0()), l_geographicMapCellPositionFactoryInterface, GeographicMapCellPositionBaseFactory__new_0(), l_geographicMapCellTypeFactory)
    return 0
    return 0
}


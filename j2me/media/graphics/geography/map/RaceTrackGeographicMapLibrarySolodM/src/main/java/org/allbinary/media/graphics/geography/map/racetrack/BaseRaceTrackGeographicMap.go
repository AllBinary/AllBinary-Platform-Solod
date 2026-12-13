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

// jclass BaseRaceTrackGeographicMap extends BasicGeographicMap implements RaceTrackGeographicMapInterface
// jfield BaseRaceTrackGeographicMap logUtil raceTrackInfo raceTrackData miniGeographicMap
var BaseRaceTrackGeographicMap__sinit int64 = 0
func BaseRaceTrackGeographicMap__clinit() int64 {
    if (BaseRaceTrackGeographicMap__sinit != 0) {
        return 0
    }
    BaseRaceTrackGeographicMap__sinit = 1
    BasicGeographicMap__clinit()
    return 0
    return 0
}
func BaseRaceTrackGeographicMap__initFields(this int64) int64 {
    BaseRaceTrackGeographicMap__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BaseRaceTrackGeographicMap__init_7(this int64, p_raceTrackInfo int64, p_raceTrackData int64, p_tiledLayer int64, p_miniGeographicMap int64, p_geographicMapCellPositionFactoryInterface int64, p_geographicMapCellPositionBaseFactory int64, p_geographicMapCellTypeFactory int64) int64 {
    var l_raceTrackInfo int64 = p_raceTrackInfo
    _ = l_raceTrackInfo
    var l_raceTrackData int64 = p_raceTrackData
    _ = l_raceTrackData
    var l_tiledLayer int64 = p_tiledLayer
    _ = l_tiledLayer
    var l_miniGeographicMap int64 = p_miniGeographicMap
    _ = l_miniGeographicMap
    var l_geographicMapCellPositionFactoryInterface int64 = p_geographicMapCellPositionFactoryInterface
    _ = l_geographicMapCellPositionFactoryInterface
    var l_geographicMapCellPositionBaseFactory int64 = p_geographicMapCellPositionBaseFactory
    _ = l_geographicMapCellPositionBaseFactory
    var l_geographicMapCellTypeFactory int64 = p_geographicMapCellTypeFactory
    _ = l_geographicMapCellTypeFactory
        BasicGeographicMap__init_9(this, jm_getId_0(l_raceTrackInfo), jm_getName_0(l_raceTrackInfo), jm_getCellTypeIdToGeographicMapCellTypeArray_0(l_raceTrackData), l_tiledLayer, jm_getForegroundBasicColor_0(l_raceTrackInfo), jm_getBackgroundBasicColor_0(l_raceTrackInfo), l_geographicMapCellPositionFactoryInterface, l_geographicMapCellPositionBaseFactory, l_geographicMapCellTypeFactory)
        if (jexc != 0) {
    return 0
    }
        BaseRaceTrackGeographicMap__initFields(this)
        BaseRaceTrackGeographicMap__uset_raceTrackInfo(this, l_raceTrackInfo)
        BaseRaceTrackGeographicMap__uset_raceTrackData(this, l_raceTrackData)
        BaseRaceTrackGeographicMap__uset_miniGeographicMap(this, l_miniGeographicMap)
        var l_miniTiledLayer int64 = jm_getAllBinaryTiledLayer_0(BaseRaceTrackGeographicMap__uget_miniGeographicMap(this))
        _ = l_miniTiledLayer
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jm_getColumns_0(l_miniTiledLayer) != jm_getColumns_0(jm_getGeographicMapCellPositionFactory_0(this)))) {
            var l_error int64 = jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_c92a0377a9ab, "RaceTrackMap has incorrect Mini Map columns: ")), jm_getColumns_0(l_miniTiledLayer)), jr_literal(&jls_4d027b7c3856, " != ")), jm_getColumns_0(jm_getGeographicMapCellPositionFactory_0(this))))
            _ = l_error
            if (jexc != 0) {
    return 0
    }
            var l_commonStrings int64 = CommonStrings__s_getInstance_0()
            _ = l_commonStrings
            if (jexc != 0) {
    return 0
    }
            jm_putF_3__hSOS(BaseRaceTrackGeographicMap__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_CONSTRUCTOR(l_commonStrings))
            if (jexc != 0) {
    return 0
    }
            jthrow(Exception__new_1(l_error))
            if (jexc != 0) {
    return 0
    }
        }
        if jt(jb(jm_getRows_0(l_miniTiledLayer) != jm_getRows_0(jm_getGeographicMapCellPositionFactory_0(this)))) {
            var l_error int64 = jr_literal(&jls_3819f431d27a, "RaceTrackMap has incorrect Mini Map rows")
            _ = l_error
            var l_commonStrings int64 = CommonStrings__s_getInstance_0()
            _ = l_commonStrings
            if (jexc != 0) {
    return 0
    }
            jm_putF_3__hSOS(BaseRaceTrackGeographicMap__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_CONSTRUCTOR(l_commonStrings))
            if (jexc != 0) {
    return 0
    }
            jthrow(Exception__new_1(l_error))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func BaseRaceTrackGeographicMap__new_7(p_raceTrackInfo int64, p_raceTrackData int64, p_tiledLayer int64, p_miniGeographicMap int64, p_geographicMapCellPositionFactoryInterface int64, p_geographicMapCellPositionBaseFactory int64, p_geographicMapCellTypeFactory int64) int64 {
    BaseRaceTrackGeographicMap__clinit()
    var this int64 = jnew(jcid_BaseRaceTrackGeographicMap, jsize_BaseRaceTrackGeographicMap)
    _ = this
    BaseRaceTrackGeographicMap__init_7(this, p_raceTrackInfo, p_raceTrackData, p_tiledLayer, p_miniGeographicMap, p_geographicMapCellPositionFactoryInterface, p_geographicMapCellPositionBaseFactory, p_geographicMapCellTypeFactory)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BaseRaceTrackGeographicMap__m_getRaceTrackInfo_0(this int64) int64 {
        return BaseRaceTrackGeographicMap__uget_raceTrackInfo(this)
    return 0
    return 0
}
func BaseRaceTrackGeographicMap__m_setRaceTrackInfo_1__pO(this int64, p_aRaceTrackInfo int64) int64 {
    var l_aRaceTrackInfo int64 = p_aRaceTrackInfo
    _ = l_aRaceTrackInfo
        BaseRaceTrackGeographicMap__uset_raceTrackInfo(this, l_aRaceTrackInfo)
    return 0
    return 0
}
func BaseRaceTrackGeographicMap__m_setMiniBasicGeographicMap_1__pO(this int64, p_miniBasicGeographicMap int64) int64 {
    var l_miniBasicGeographicMap int64 = p_miniBasicGeographicMap
    _ = l_miniBasicGeographicMap
        BaseRaceTrackGeographicMap__uset_miniGeographicMap(this, l_miniBasicGeographicMap)
    return 0
    return 0
}
func BaseRaceTrackGeographicMap__m_getMiniBasicGeographicMap_0(this int64) int64 {
        return BaseRaceTrackGeographicMap__uget_miniGeographicMap(this)
    return 0
    return 0
}
func BaseRaceTrackGeographicMap__m_getRaceTrackData_0(this int64) int64 {
        return BaseRaceTrackGeographicMap__uget_raceTrackData(this)
    return 0
    return 0
}
func BaseRaceTrackGeographicMap__m_setRaceTrackData_1__pO(this int64, p_raceTrackData int64) int64 {
    var l_raceTrackData int64 = p_raceTrackData
    _ = l_raceTrackData
        BaseRaceTrackGeographicMap__uset_raceTrackData(this, l_raceTrackData)
    return 0
    return 0
}
func BaseRaceTrackGeographicMap__m_getId_0(this int64) int64 {
        return BasicGeographicMap__m_getId_0(this)
    return 0
    return 0
}
func BaseRaceTrackGeographicMap__m_getName_0(this int64) int64 {
        return BasicGeographicMap__m_getName_0(this)
    return 0
    return 0
}
func BaseRaceTrackGeographicMap__m_reset_0(this int64) int64 {
        BasicGeographicMap__m_reset_0(this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BaseRaceTrackGeographicMap__m_getAllBinaryTiledLayer_0(this int64) int64 {
        return BasicGeographicMap__m_getAllBinaryTiledLayer_0(this)
    return 0
    return 0
}
func BaseRaceTrackGeographicMap__m_getCellTypeFromMapCellTypeInt_1__pI(this int64, p_cellTypeId int64) int64 {
    var l_cellTypeId int64 = p_cellTypeId
    _ = l_cellTypeId
        return BasicGeographicMap__m_getCellTypeFromMapCellTypeInt_1__hI(this, l_cellTypeId)
    return 0
    return 0
}
func BaseRaceTrackGeographicMap__m_getCellTypeAt_1__pO(this int64, p_cellPosition int64) int64 {
    var l_cellPosition int64 = p_cellPosition
    _ = l_cellPosition
        return BasicGeographicMap__m_getCellTypeAt_1__hO__xGeographicMapCellPosition(this, l_cellPosition)
    return 0
    return 0
}
func BaseRaceTrackGeographicMap__m_getForegroundBasicColor_0(this int64) int64 {
        return BasicGeographicMap__m_getForegroundBasicColor_0(this)
    return 0
    return 0
}
func BaseRaceTrackGeographicMap__m_getBackgroundBasicColor_0(this int64) int64 {
        return BasicGeographicMap__m_getBackgroundBasicColor_0(this)
    return 0
    return 0
}
var jls_c92a0377a9ab int64 = 0
var jls_4d027b7c3856 int64 = 0
var jls_3819f431d27a int64 = 0


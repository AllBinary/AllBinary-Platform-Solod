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

// jclass RaceTrackGeographicMap extends BaseRaceTrackGeographicMap
// jfield RaceTrackGeographicMap customMapGenerator
var RaceTrackGeographicMap__sinit int64 = 0
func RaceTrackGeographicMap__clinit() int64 {
    if (RaceTrackGeographicMap__sinit != 0) {
        return 0
    }
    RaceTrackGeographicMap__sinit = 1
    BaseRaceTrackGeographicMap__clinit()
    return 0
    return 0
}
func RaceTrackGeographicMap__initFields(this int64) int64 {
    return 0
    return 0
}
func RaceTrackGeographicMap__init_7(this int64, p_raceTrackInfo int64, p_raceTrackData int64, p_tiledLayerFactoryInterface int64, p_geographicMapCellPositionFactoryInterface int64, p_geographicMapCellPositionBaseFactory int64, p_geographicMapCellTypeFactory int64, p_customMapGeneratorBaseFactory int64) int64 {
    var l_raceTrackInfo int64 = p_raceTrackInfo
    _ = l_raceTrackInfo
    var l_raceTrackData int64 = p_raceTrackData
    _ = l_raceTrackData
    var l_tiledLayerFactoryInterface int64 = p_tiledLayerFactoryInterface
    _ = l_tiledLayerFactoryInterface
    var l_geographicMapCellPositionFactoryInterface int64 = p_geographicMapCellPositionFactoryInterface
    _ = l_geographicMapCellPositionFactoryInterface
    var l_geographicMapCellPositionBaseFactory int64 = p_geographicMapCellPositionBaseFactory
    _ = l_geographicMapCellPositionBaseFactory
    var l_geographicMapCellTypeFactory int64 = p_geographicMapCellTypeFactory
    _ = l_geographicMapCellTypeFactory
    var l_customMapGeneratorBaseFactory int64 = p_customMapGeneratorBaseFactory
    _ = l_customMapGeneratorBaseFactory
        BaseRaceTrackGeographicMap__init_7(this, l_raceTrackInfo, l_raceTrackData, jm_getInstance_2__hOO__xRaceTrackInfo_RaceTrackData(l_tiledLayerFactoryInterface, l_raceTrackInfo, l_raceTrackData), jm_getInstance_5__hOOOOO__xRaceTrackInfo_RaceTrackData_AllBinaryTiledLayerFactoryInterface_GeographicMapCellPositionFactoryInterface_GeographicMapCellTypeFactory(BasicGeographicMapFactory__new_0(), l_raceTrackInfo, l_raceTrackData, l_tiledLayerFactoryInterface, l_geographicMapCellPositionFactoryInterface, l_geographicMapCellTypeFactory), l_geographicMapCellPositionFactoryInterface, l_geographicMapCellPositionBaseFactory, l_geographicMapCellTypeFactory)
        if (jexc != 0) {
    return 0
    }
        RaceTrackGeographicMap__initFields(this)
        RaceTrackGeographicMap__uset_customMapGenerator(this, jm_create_1__hO(l_customMapGeneratorBaseFactory, this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RaceTrackGeographicMap__new_7(p_raceTrackInfo int64, p_raceTrackData int64, p_tiledLayerFactoryInterface int64, p_geographicMapCellPositionFactoryInterface int64, p_geographicMapCellPositionBaseFactory int64, p_geographicMapCellTypeFactory int64, p_customMapGeneratorBaseFactory int64) int64 {
    RaceTrackGeographicMap__clinit()
    var this int64 = jnew(jcid_RaceTrackGeographicMap, jsize_RaceTrackGeographicMap)
    _ = this
    RaceTrackGeographicMap__init_7(this, p_raceTrackInfo, p_raceTrackData, p_tiledLayerFactoryInterface, p_geographicMapCellPositionFactoryInterface, p_geographicMapCellPositionBaseFactory, p_geographicMapCellTypeFactory, p_customMapGeneratorBaseFactory)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func RaceTrackGeographicMap__m_getCustomMapGenerator_0(this int64) int64 {
        return RaceTrackGeographicMap__uget_customMapGenerator(this)
    return 0
    return 0
}
func RaceTrackGeographicMap__m_isValid_1__pO(this int64, p_geographicMapCellPosition int64) int64 {
    var l_geographicMapCellPosition int64 = p_geographicMapCellPosition
    _ = l_geographicMapCellPosition
        var l_customMapArray int64 = jm_getCustomMapArray_0(RaceTrackGeographicMap__uget_customMapGenerator(this))
        _ = l_customMapArray
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jm_getColumn_0(l_geographicMapCellPosition) >= jr_alen(jr_aget(l_customMapArray, 0)))) {
            var l_stringBuffer int64 = StringMaker__new_0()
            _ = l_stringBuffer
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jr_literal(&jls_dfc1425fb700, "Column: "))
            if (jexc != 0) {
    return 0
    }
            jm_appendint_1__hI(l_stringBuffer, jm_getColumn_0(l_geographicMapCellPosition))
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jr_literal(&jls_36199dfc44c5, " not in: "))
            if (jexc != 0) {
    return 0
    }
            jm_appendint_1__hI(l_stringBuffer, jr_alen(jr_aget(l_customMapArray, 0)))
            if (jexc != 0) {
    return 0
    }
            jm_putF_3__hSOS(RaceTrackGeographicMap__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_IS_VALID(RaceTrackGeographicMap__uget_commonStrings(this)))
            if (jexc != 0) {
    return 0
    }
            if jt(jb(jm_getColumn_0(l_geographicMapCellPosition) == jr_alen(jr_aget(l_customMapArray, 0)))) {
                return 1
            } else {
                return 0
            }
        } else if jt(jb(jm_getRow_0(l_geographicMapCellPosition) > jr_alen(l_customMapArray))) {
            var l_stringBuffer int64 = StringMaker__new_0()
            _ = l_stringBuffer
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jr_literal(&jls_019805e00b5c, "Row: "))
            if (jexc != 0) {
    return 0
    }
            jm_appendint_1__hI(l_stringBuffer, jm_getRow_0(l_geographicMapCellPosition))
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(l_stringBuffer, jr_literal(&jls_36199dfc44c5, " not in: "))
            if (jexc != 0) {
    return 0
    }
            jm_appendint_1__hI(l_stringBuffer, jr_alen(l_customMapArray))
            if (jexc != 0) {
    return 0
    }
            jm_putF_3__hSOS(RaceTrackGeographicMap__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_IS_VALID(RaceTrackGeographicMap__uget_commonStrings(this)))
            if (jexc != 0) {
    return 0
    }
            if jt(jb(jm_getRow_0(l_geographicMapCellPosition) == jr_alen(l_customMapArray))) {
                return 1
            } else {
                return 0
            }
        }
        return 1
    return 0
    return 0
}
var jls_dfc1425fb700 int64 = 0
var jls_36199dfc44c5 int64 = 0
var jls_019805e00b5c int64 = 0


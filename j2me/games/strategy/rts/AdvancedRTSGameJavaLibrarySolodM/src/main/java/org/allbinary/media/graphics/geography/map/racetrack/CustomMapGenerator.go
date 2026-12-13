// 
// AllBinary Open License Version 1 
// Copyright (c) 2006 AllBinary 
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

// jclass CustomMapGenerator extends CustomMapGeneratorBase
// jfield CustomMapGenerator customMapArray raceTrackGeographicMap geographicMapCellTypeFactory dropCellPositionHistory
var CustomMapGenerator__sinit int64 = 0
func CustomMapGenerator__clinit() int64 {
    if (CustomMapGenerator__sinit != 0) {
        return 0
    }
    CustomMapGenerator__sinit = 1
    CustomMapGeneratorBase__clinit()
    return 0
    return 0
}
func CustomMapGenerator__initFields(this int64) int64 {
    CustomMapGenerator__uset_dropCellPositionHistory(this, DropCellPositionHistory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func CustomMapGenerator__init_1(this int64, p_raceTrackGeographicMap int64) int64 {
    var l_raceTrackGeographicMap int64 = p_raceTrackGeographicMap
    _ = l_raceTrackGeographicMap
    CustomMapGeneratorBase__init_0(this)
    if (jexc != 0) {
        return 0
    }
    CustomMapGenerator__initFields(this)
        CustomMapGenerator__uset_raceTrackGeographicMap(this, l_raceTrackGeographicMap)
        CustomMapGenerator__uset_geographicMapCellTypeFactory(this, jm_getGeographicMapCellTypeFactory_0(CustomMapGenerator__uget_raceTrackGeographicMap(this)))
        if (jexc != 0) {
    return 0
    }
        var l_mapArray int64 = jm_getMapArray_0(jm_getRaceTrackData_0(l_raceTrackGeographicMap))
        _ = l_mapArray
        if (jexc != 0) {
    return 0
    }
        var l_size2 int64 = jr_alen(jr_aget(l_mapArray, 0))
        _ = l_size2
        if (jexc != 0) {
    return 0
    }
        CustomMapGenerator__uset_customMapArray(this, jr_newArray2(jr_alen(l_mapArray), l_size2))
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jt(jb(jr_alen(l_mapArray) != jr_alen(CustomMapGenerator__uget_customMapArray(this)))) || jt(jb(jr_alen(jr_aget(l_mapArray, 0)) != jr_alen(jr_aget(CustomMapGenerator__uget_customMapArray(this), 0)))))) {
            jthrow(Exception__new_1(jr_literal(&jls_d9840508e548, "Array Incorrect")))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func CustomMapGenerator__new_1(p_raceTrackGeographicMap int64) int64 {
    CustomMapGenerator__clinit()
    var this int64 = jnew(jcid_CustomMapGenerator, jsize_CustomMapGenerator)
    _ = this
    CustomMapGenerator__init_1(this, p_raceTrackGeographicMap)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CustomMapGenerator__m_copyMapIntoCustomMap_0(this int64) int64 {
        var l_mapArray int64 = jm_getMapArray_0(jm_getRaceTrackData_0(CustomMapGenerator__uget_raceTrackGeographicMap(this)))
        _ = l_mapArray
        if (jexc != 0) {
    return 0
    }
        var l_startIndex2 int64 = ji(jr_alen(jr_aget(l_mapArray, 0)) - 1)
        _ = l_startIndex2
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = ji(jr_alen(l_mapArray) - 1)
        _ = l_index
            var jfirst_N77438 bool = true
_ = jfirst_N77438
            for {
                if (!jfirst_N77438) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N77438 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            {
                var l_index2 int64 = l_startIndex2
            _ = l_index2
                var jfirst_N77446 bool = true
_ = jfirst_N77446
                for {
                    if (!jfirst_N77446) {
                        l_index2 = ji(l_index2 - 1)
                    }
                    jfirst_N77446 = false
                    if (!jt(jb(l_index2 >= 0))) {
                        break
                    }
                jr_aset(jr_aget(CustomMapGenerator__uget_customMapArray(this), l_index), l_index2, jm_getCustomType_3__hIIU(this, l_index2, l_index, jr_aget(jr_aget(l_mapArray, l_index), l_index2)))
                if (jexc != 0) {
    break
    }
                }
            }
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CustomMapGenerator__m_getCustomType_3__pIII(this int64, p_column int64, p_row int64, p_currentType int64) int64 {
    var l_column int64 = p_column
    _ = l_column
    var l_row int64 = p_row
    _ = l_row
    var l_currentType int64 = p_currentType
    _ = l_currentType
        var l_emptyType int64 = jm_getEmptyType_0(CustomMapGenerator__uget_geographicMapCellTypeFactory(this))
        _ = l_emptyType
        if (jexc != 0) {
    return 0
    }
        var l_geographicMapCellPositionFactory int64 = jm_getGeographicMapCellPositionFactory_0(CustomMapGenerator__uget_raceTrackGeographicMap(this))
        _ = l_geographicMapCellPositionFactory
        if (jexc != 0) {
    return 0
    }
        var l_cellPosition int64 = jm_getAt_2__hII(l_geographicMapCellPositionFactory, l_column, l_row)
        _ = l_cellPosition
        if (jexc != 0) {
    return 0
    }
        if jt(jm_isCellPositionWithDrop_1__hO__xCellPosition(CustomMapGenerator__uget_dropCellPositionHistory(this), l_cellPosition)) {
            var l_layer int64 = jm_getLayerInterface_1__hO__xCellPosition(CustomMapGenerator__uget_dropCellPositionHistory(this), l_cellPosition)
            _ = l_layer
            if (jexc != 0) {
    return 0
    }
            if jt(jb(l_layer == AllBinaryLayer__sget_NULL_ALLBINARY_LAYER())) {
                return l_emptyType
            }
            var l_rtsLayer int64 = l_layer
            _ = l_rtsLayer
            if jt(jnot((jb(jm_getType_0(l_rtsLayer) == WaypointLayer__s_getStaticType_0())))) {
                return l_emptyType
            }
        }
        return l_currentType
    return 0
    return 0
}
func CustomMapGenerator__m_getCustomMapArray_0(this int64) int64 {
        return CustomMapGenerator__uget_customMapArray(this)
    return 0
    return 0
}
var jls_d9840508e548 int64 = 0


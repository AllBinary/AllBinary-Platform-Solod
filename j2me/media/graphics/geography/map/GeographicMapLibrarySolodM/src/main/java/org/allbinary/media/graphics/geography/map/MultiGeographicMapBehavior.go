// 
// AllBinary Open License Version 1 
// Copyright (c) 2022 AllBinary 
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
// jpackage org.allbinary.media.graphics.geography.map

// jclass MultiGeographicMapBehavior extends Object
var MultiGeographicMapBehavior__sinit int64 = 0
func MultiGeographicMapBehavior__clinit() int64 {
    if (MultiGeographicMapBehavior__sinit != 0) {
        return 0
    }
    MultiGeographicMapBehavior__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func MultiGeographicMapBehavior__initFields(this int64) int64 {
    return 0
    return 0
}
func MultiGeographicMapBehavior__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return MultiGeographicMapBehavior__initFields(this)
    return 0
}
func MultiGeographicMapBehavior__new_0() int64 {
    MultiGeographicMapBehavior__clinit()
    var this int64 = jnew(jcid_MultiGeographicMapBehavior, jsize_MultiGeographicMapBehavior)
    _ = this
    MultiGeographicMapBehavior__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func MultiGeographicMapBehavior__m_getCellTypeAt_3__pAAO(this int64, p_geographicMapInterfaceArray int64, p_geographicMapCellTypeArray int64, p_geographicMapCellPosition int64) int64 {
    var l_geographicMapInterfaceArray int64 = p_geographicMapInterfaceArray
    _ = l_geographicMapInterfaceArray
    var l_geographicMapCellTypeArray int64 = p_geographicMapCellTypeArray
    _ = l_geographicMapCellTypeArray
    var l_geographicMapCellPosition int64 = p_geographicMapCellPosition
    _ = l_geographicMapCellPosition
        var l_size int64 = jr_alen(l_geographicMapInterfaceArray)
        _ = l_size
        var l_cellType int64 = GeographicMapCellType__sget_NULL_GEOGRAPHIC_MAP_CELL_TYPE()
        _ = l_cellType
        {
            var l_index int64 = l_size
        _ = l_index
            var jfirst_N68073 bool = true
_ = jfirst_N68073
            for {
                jfirst_N68073 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            l_cellType = jm_getCellTypeAt_1__hO__xGeographicMapCellPosition(jr_aget(l_geographicMapInterfaceArray, l_index), l_geographicMapCellPosition)
            if (jexc != 0) {
    break
    }
            jr_aset(l_geographicMapCellTypeArray, l_index, l_cellType)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return l_geographicMapCellTypeArray
    return 0
    return 0
}


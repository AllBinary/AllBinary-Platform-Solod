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
// jpackage org.allbinary.media.graphics.geography.map

// jclass GeographicMapCellTypeFactory extends Object
// jfield GeographicMapCellTypeFactory logUtil geographicMapCellTypeArray
var GeographicMapCellTypeFactory__sinit int64 = 0
var GeographicMapCellTypeFactory__sv_instance int64 = 0
func GeographicMapCellTypeFactory__sget_instance() int64 {
    GeographicMapCellTypeFactory__clinit()
    return GeographicMapCellTypeFactory__sv_instance
    return 0
}
func GeographicMapCellTypeFactory__sset_instance(v int64) int64 {
    GeographicMapCellTypeFactory__clinit()
    GeographicMapCellTypeFactory__sv_instance = v
    return v
    return 0
}
func GeographicMapCellTypeFactory__clinit() int64 {
    if (GeographicMapCellTypeFactory__sinit != 0) {
        return 0
    }
    GeographicMapCellTypeFactory__sinit = 1
    Object__clinit()
    GeographicMapCellTypeFactory__sv_instance = GeographicMapCellTypeFactory__new_0()
    return 0
    return 0
}
func GeographicMapCellTypeFactory__initFields(this int64) int64 {
    GeographicMapCellTypeFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    GeographicMapCellTypeFactory__uset_geographicMapCellTypeArray(this, jr_newArray(512))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GeographicMapCellTypeFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return GeographicMapCellTypeFactory__initFields(this)
    return 0
}
func GeographicMapCellTypeFactory__new_0() int64 {
    GeographicMapCellTypeFactory__clinit()
    var this int64 = jnew(jcid_GeographicMapCellTypeFactory, jsize_GeographicMapCellTypeFactory)
    _ = this
    GeographicMapCellTypeFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GeographicMapCellTypeFactory__s_getInstance_0() int64 {
    GeographicMapCellTypeFactory__clinit()
        return GeographicMapCellTypeFactory__sget_instance()
    return 0
    return 0
}
func GeographicMapCellTypeFactory__m_get_1__pI(this int64, p_type int64) int64 {
    var l_type int64 = p_type
    _ = l_type
        return jr_aget(GeographicMapCellTypeFactory__uget_geographicMapCellTypeArray(this), l_type)
    return 0
    return 0
}
func GeographicMapCellTypeFactory__m_getGeographicMapCellTypeArray_0(this int64) int64 {
        return GeographicMapCellTypeFactory__uget_geographicMapCellTypeArray(this)
    return 0
    return 0
}
func GeographicMapCellTypeFactory__m_getStartType_0(this int64) int64 {
        jthrow(RuntimeException__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GeographicMapCellTypeFactory__m_getEndType_0(this int64) int64 {
        jthrow(RuntimeException__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GeographicMapCellTypeFactory__m_getEmptyType_0(this int64) int64 {
        jthrow(RuntimeException__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GeographicMapCellTypeFactory__m_isPath_1__pO(this int64, p_cellType int64) int64 {
    var l_cellType int64 = p_cellType
    _ = l_cellType
        jthrow(RuntimeException__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}


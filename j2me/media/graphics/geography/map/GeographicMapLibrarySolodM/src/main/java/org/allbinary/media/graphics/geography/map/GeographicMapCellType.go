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

// jclass GeographicMapCellType extends Object
// jfield GeographicMapCellType logUtil type
var GeographicMapCellType__sinit int64 = 0
var GeographicMapCellType__sv_NULL_GEOGRAPHIC_MAP_CELL_TYPE_ARRAY int64 = 0
func GeographicMapCellType__sget_NULL_GEOGRAPHIC_MAP_CELL_TYPE_ARRAY() int64 {
    GeographicMapCellType__clinit()
    return GeographicMapCellType__sv_NULL_GEOGRAPHIC_MAP_CELL_TYPE_ARRAY
    return 0
}
func GeographicMapCellType__sset_NULL_GEOGRAPHIC_MAP_CELL_TYPE_ARRAY(v int64) int64 {
    GeographicMapCellType__clinit()
    GeographicMapCellType__sv_NULL_GEOGRAPHIC_MAP_CELL_TYPE_ARRAY = v
    return v
    return 0
}
var GeographicMapCellType__sv_NULL_GEOGRAPHIC_MAP_CELL_TYPE int64 = 0
func GeographicMapCellType__sget_NULL_GEOGRAPHIC_MAP_CELL_TYPE() int64 {
    GeographicMapCellType__clinit()
    return GeographicMapCellType__sv_NULL_GEOGRAPHIC_MAP_CELL_TYPE
    return 0
}
func GeographicMapCellType__sset_NULL_GEOGRAPHIC_MAP_CELL_TYPE(v int64) int64 {
    GeographicMapCellType__clinit()
    GeographicMapCellType__sv_NULL_GEOGRAPHIC_MAP_CELL_TYPE = v
    return v
    return 0
}
func GeographicMapCellType__clinit() int64 {
    if (GeographicMapCellType__sinit != 0) {
        return 0
    }
    GeographicMapCellType__sinit = 1
    Object__clinit()
    GeographicMapCellType__sv_NULL_GEOGRAPHIC_MAP_CELL_TYPE_ARRAY = jr_newArray(0)
    GeographicMapCellType__sv_NULL_GEOGRAPHIC_MAP_CELL_TYPE = GeographicMapCellType__new_2(Integer__sget_MIN_VALUE(), 0)
    return 0
    return 0
}
func GeographicMapCellType__initFields(this int64) int64 {
    GeographicMapCellType__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GeographicMapCellType__init_2(this int64, p_type int64, p_reset int64) int64 {
    var l_type int64 = p_type
    _ = l_type
    var l_reset int64 = p_reset
    _ = l_reset
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    GeographicMapCellType__initFields(this)
        GeographicMapCellType__uset_type(this, l_type)
        if jt(jb(l_type != Integer__sget_MIN_VALUE())) {
            var l_geographicMapCellTypeFactory int64 = GeographicMapCellTypeFactory__s_getInstance_0()
            _ = l_geographicMapCellTypeFactory
            if (jexc != 0) {
    return 0
    }
            var l_geographicMapCellTypeArray int64 = jm_getGeographicMapCellTypeArray_0(l_geographicMapCellTypeFactory)
            _ = l_geographicMapCellTypeArray
            if (jexc != 0) {
    return 0
    }
            if jt(jb(jt(jb(jr_aget(l_geographicMapCellTypeArray, l_type) == 0)) || jt(jb(l_reset == 1)))) {
                jr_aset(l_geographicMapCellTypeArray, l_type, this)
                if (jexc != 0) {
    return 0
    }
            } else {
                if jt(jb(l_reset != (-1))) {
                    jthrow(RuntimeException__new_0())
                    if (jexc != 0) {
    return 0
    }
                }
            }
        }
    return 0
    return 0
}
func GeographicMapCellType__new_2(p_type int64, p_reset int64) int64 {
    GeographicMapCellType__clinit()
    var this int64 = jnew(jcid_GeographicMapCellType, jsize_GeographicMapCellType)
    _ = this
    GeographicMapCellType__init_2(this, p_type, p_reset)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GeographicMapCellType__m_getType_0(this int64) int64 {
        return GeographicMapCellType__uget_type(this)
    return 0
    return 0
}
func GeographicMapCellType__m_toString_0(this int64) int64 {
        return jm_toString_0(jm_getAt_1__hI(SmallIntegerSingletonFactory__s_getInstance_0(), GeographicMapCellType__uget_type(this)))
    return 0
    return 0
}


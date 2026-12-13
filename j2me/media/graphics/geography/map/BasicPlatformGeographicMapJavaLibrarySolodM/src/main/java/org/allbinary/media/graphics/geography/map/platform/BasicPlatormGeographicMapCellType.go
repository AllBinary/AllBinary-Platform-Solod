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
// jpackage org.allbinary.media.graphics.geography.map.platform

// jclass BasicPlatormGeographicMapCellType extends Object
// jfield BasicPlatormGeographicMapCellType types
var BasicPlatormGeographicMapCellType__sinit int64 = 0
func BasicPlatormGeographicMapCellType__clinit() int64 {
    if (BasicPlatormGeographicMapCellType__sinit != 0) {
        return 0
    }
    BasicPlatormGeographicMapCellType__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func BasicPlatormGeographicMapCellType__initFields(this int64) int64 {
    return 0
    return 0
}
func BasicPlatormGeographicMapCellType__s_createType_1__pI(p_type int64) int64 {
    BasicPlatormGeographicMapCellType__clinit()
    var l_type int64 = p_type
    _ = l_type
        var l_types int64 = BasicArrayListS__new_1(1)
        _ = l_types
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hU(l_types, jm_getAt_1__hI(SmallIntegerSingletonFactory__s_getInstance_0(), l_type))
        if (jexc != 0) {
    return 0
    }
        var l_basicPlatormGeographicMapCellType int64 = BasicPlatormGeographicMapCellType__new_1(l_types)
        _ = l_basicPlatormGeographicMapCellType
        if (jexc != 0) {
    return 0
    }
        return l_basicPlatormGeographicMapCellType
    return 0
    return 0
}
func BasicPlatormGeographicMapCellType__init_1(this int64, p_types int64) int64 {
    var l_types int64 = p_types
    _ = l_types
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    BasicPlatormGeographicMapCellType__initFields(this)
        var l_size int64 = jm_size_0(l_types)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        var l_typeArray int64 = jr_newArray(l_size)
        _ = l_typeArray
        if (jexc != 0) {
    return 0
    }
        var l_typeAsInteger int64 = 0
        _ = l_typeAsInteger
        var l_type int64 = 0
        _ = l_type
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N67208 bool = true
_ = jfirst_N67208
            for {
                if (!jfirst_N67208) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N67208 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_typeAsInteger = (jm_get_1__hI(l_types, l_index))
            if (jexc != 0) {
    break
    }
            l_type = jm_intValue_0(l_typeAsInteger)
            if (jexc != 0) {
    break
    }
            GeographicMapCellType__new_2(l_type, 0)
            if (jexc != 0) {
    break
    }
            jr_aset(l_typeArray, l_index, l_type)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        BasicPlatormGeographicMapCellType__uset_types(this, l_typeArray)
    return 0
    return 0
}
func BasicPlatormGeographicMapCellType__new_1(p_types int64) int64 {
    BasicPlatormGeographicMapCellType__clinit()
    var this int64 = jnew(jcid_BasicPlatormGeographicMapCellType, jsize_BasicPlatormGeographicMapCellType)
    _ = this
    BasicPlatormGeographicMapCellType__init_1(this, p_types)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicPlatormGeographicMapCellType__m_isType_1__pO(this int64, p_type int64) int64 {
    var l_type int64 = p_type
    _ = l_type
        return jm_hasType_1__hI(this, jm_getType_0(l_type))
    return 0
    return 0
}
func BasicPlatormGeographicMapCellType__m_hasType_1__pI(this int64, p_type int64) int64 {
    var l_type int64 = p_type
    _ = l_type
        var l_size int64 = jr_alen(BasicPlatormGeographicMapCellType__uget_types(this))
        _ = l_size
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N67657 bool = true
_ = jfirst_N67657
            for {
                if (!jfirst_N67657) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N67657 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            if jt(jb(jr_aget(BasicPlatormGeographicMapCellType__uget_types(this), l_index) == l_type)) {
                return 1
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return 0
    return 0
    return 0
}


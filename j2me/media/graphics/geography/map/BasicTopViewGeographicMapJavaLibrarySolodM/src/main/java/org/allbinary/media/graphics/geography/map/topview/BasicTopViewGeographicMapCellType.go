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
// jpackage org.allbinary.media.graphics.geography.map.topview

// jclass BasicTopViewGeographicMapCellType extends Object
// jfield BasicTopViewGeographicMapCellType logUtil name cost types
var BasicTopViewGeographicMapCellType__sinit int64 = 0
func BasicTopViewGeographicMapCellType__clinit() int64 {
    if (BasicTopViewGeographicMapCellType__sinit != 0) {
        return 0
    }
    BasicTopViewGeographicMapCellType__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func BasicTopViewGeographicMapCellType__initFields(this int64) int64 {
    BasicTopViewGeographicMapCellType__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BasicTopViewGeographicMapCellType__s_createType_3__pSII(p_name int64, p_type int64, p_cost int64) int64 {
    BasicTopViewGeographicMapCellType__clinit()
    var l_name int64 = p_name
    _ = l_name
    var l_type int64 = p_type
    _ = l_type
    var l_cost int64 = p_cost
    _ = l_cost
        var l_types int64 = BasicArrayListS__new_1(1)
        _ = l_types
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hI(l_types, l_type)
        if (jexc != 0) {
    return 0
    }
        return BasicTopViewGeographicMapCellType__new_3(l_name, l_types, l_cost)
    return 0
    return 0
}
func BasicTopViewGeographicMapCellType__init_3(this int64, p_name int64, p_types int64, p_cost int64) int64 {
    var l_name int64 = p_name
    _ = l_name
    var l_types int64 = p_types
    _ = l_types
    var l_cost int64 = p_cost
    _ = l_cost
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    BasicTopViewGeographicMapCellType__initFields(this)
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
            var jfirst_N68323 bool = true
_ = jfirst_N68323
            for {
                if (!jfirst_N68323) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N68323 = false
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
            if jt(jb(jr_aget(jm_getGeographicMapCellTypeArray_0(GeographicMapCellTypeFactory__s_getInstance_0()), l_type) == 0)) {
                RaceTrackGeographicMapCellType__new_4(l_name, l_type, l_cost, 0)
                if (jexc != 0) {
    break
    }
            } else {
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
        BasicTopViewGeographicMapCellType__uset_name(this, l_name)
        BasicTopViewGeographicMapCellType__uset_cost(this, l_cost)
        BasicTopViewGeographicMapCellType__uset_types(this, l_typeArray)
    return 0
    return 0
}
func BasicTopViewGeographicMapCellType__new_3(p_name int64, p_types int64, p_cost int64) int64 {
    BasicTopViewGeographicMapCellType__clinit()
    var this int64 = jnew(jcid_BasicTopViewGeographicMapCellType, jsize_BasicTopViewGeographicMapCellType)
    _ = this
    BasicTopViewGeographicMapCellType__init_3(this, p_name, p_types, p_cost)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicTopViewGeographicMapCellType__m_isType_1__pO(this int64, p_type int64) int64 {
    var l_type int64 = p_type
    _ = l_type
        return jm_hasType_1__hI(this, jm_getType_0(l_type))
    return 0
    return 0
}
func BasicTopViewGeographicMapCellType__m_hasType_1__pI(this int64, p_type int64) int64 {
    var l_type int64 = p_type
    _ = l_type
        var l_size int64 = jr_alen(BasicTopViewGeographicMapCellType__uget_types(this))
        _ = l_size
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N68949 bool = true
_ = jfirst_N68949
            for {
                if (!jfirst_N68949) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N68949 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            if jt(jb(jr_aget(BasicTopViewGeographicMapCellType__uget_types(this), l_index) == l_type)) {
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
func BasicTopViewGeographicMapCellType__m_getTypes_0(this int64) int64 {
        return BasicTopViewGeographicMapCellType__uget_types(this)
    return 0
    return 0
}
func BasicTopViewGeographicMapCellType__m_toString_0(this int64) int64 {
        var l_stringMaker int64 = StringMaker__new_0()
        _ = l_stringMaker
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jr_alen(BasicTopViewGeographicMapCellType__uget_types(this))
        _ = l_size
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N69276 bool = true
_ = jfirst_N69276
            for {
                if (!jfirst_N69276) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N69276 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            jm_append_1__hS(jm_appendint_1__hI(l_stringMaker, jr_aget(BasicTopViewGeographicMapCellType__uget_types(this), l_index)), jgetf_COMMA(CommonSeps__s_getInstance_0()))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringMaker)
    return 0
    return 0
}


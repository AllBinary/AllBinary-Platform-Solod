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
// jpackage org.allbinary.graphics.color

// jclass BasicColorCacheFactory extends Object
// jfield BasicColorCacheFactory hashtable
var BasicColorCacheFactory__sinit int64 = 0
var BasicColorCacheFactory__sv_instance int64 = 0
func BasicColorCacheFactory__sget_instance() int64 {
    BasicColorCacheFactory__clinit()
    return BasicColorCacheFactory__sv_instance
    return 0
}
func BasicColorCacheFactory__sset_instance(v int64) int64 {
    BasicColorCacheFactory__clinit()
    BasicColorCacheFactory__sv_instance = v
    return v
    return 0
}
func BasicColorCacheFactory__clinit() int64 {
    if (BasicColorCacheFactory__sinit != 0) {
        return 0
    }
    BasicColorCacheFactory__sinit = 1
    Object__clinit()
    BasicColorCacheFactory__sv_instance = BasicColorCacheFactory__new_0()
    return 0
    return 0
}
func BasicColorCacheFactory__initFields(this int64) int64 {
    BasicColorCacheFactory__uset_hashtable(this, jm_createHashtable_0(StdUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BasicColorCacheFactory__s_getInstance_0() int64 {
    BasicColorCacheFactory__clinit()
        return BasicColorCacheFactory__sget_instance()
    return 0
    return 0
}
func BasicColorCacheFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    BasicColorCacheFactory__initFields(this)
    return 0
    return 0
}
func BasicColorCacheFactory__new_0() int64 {
    BasicColorCacheFactory__clinit()
    var this int64 = jnew(jcid_BasicColorCacheFactory, jsize_BasicColorCacheFactory)
    _ = this
    BasicColorCacheFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicColorCacheFactory__m_add_1__pO(this int64, p_basicDefaultColor int64) int64 {
    var l_basicDefaultColor int64 = p_basicDefaultColor
    _ = l_basicDefaultColor
        jm_put_2__hOO__xInteger_BasicColor(BasicColorCacheFactory__uget_hashtable(this), Integer__new_1(jm_intValue_0(l_basicDefaultColor)), l_basicDefaultColor)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicColorCacheFactory__m_getAndOrCreate_1__pO(this int64, p_integer int64) int64 {
    var l_integer int64 = p_integer
    _ = l_integer
        var l_basicColor int64 = jm_get_1__hO__xInteger(BasicColorCacheFactory__uget_hashtable(this), l_integer)
        _ = l_basicColor
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_basicColor == 0)) {
            l_basicColor = jm_createInstance_1__hI(BasicColorFactory__s_getInstance_0(), jm_intValue_0(l_integer))
            if (jexc != 0) {
    return 0
    }
            jm_put_2__hOO__xInteger_BasicColor(BasicColorCacheFactory__uget_hashtable(this), l_integer, l_basicColor)
            if (jexc != 0) {
    return 0
    }
        }
        return l_basicColor
    return 0
    return 0
}


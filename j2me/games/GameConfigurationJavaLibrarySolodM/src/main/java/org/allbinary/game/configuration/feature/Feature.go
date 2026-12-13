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
// jpackage org.allbinary.game.configuration.feature

// jclass Feature extends Object
// jfield Feature name
var Feature__sinit int64 = 0
var Feature__sv_hashtable int64 = 0
func Feature__sget_hashtable() int64 {
    Feature__clinit()
    return Feature__sv_hashtable
    return 0
}
func Feature__sset_hashtable(v int64) int64 {
    Feature__clinit()
    Feature__sv_hashtable = v
    return v
    return 0
}
func Feature__clinit() int64 {
    if (Feature__sinit != 0) {
        return 0
    }
    Feature__sinit = 1
    Object__clinit()
    Feature__sv_hashtable = jm_createHashtable_0(StdUtil__s_getInstance_0())
    return 0
    return 0
}
func Feature__initFields(this int64) int64 {
    return 0
    return 0
}
func Feature__init_1(this int64, p_name int64) int64 {
    var l_name int64 = p_name
    _ = l_name
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    Feature__initFields(this)
        Feature__uset_name(this, l_name)
        Feature__s_add_2__hSO(l_name, this)
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hO(ChangedGameFeatureListener__s_getInstance_0(), this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func Feature__new_1(p_name int64) int64 {
    Feature__clinit()
    var this int64 = jnew(jcid_Feature, jsize_Feature)
    _ = this
    Feature__init_1(this, p_name)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func Feature__s_getInstance_1__pS(p_name int64) int64 {
    Feature__clinit()
    var l_name int64 = p_name
    _ = l_name
        return jm_get_1__hS(Feature__sget_hashtable(), l_name)
    return 0
    return 0
}
func Feature__s_add_2__pSO(p_name int64, p_gameFeature int64) int64 {
    Feature__clinit()
    var l_name int64 = p_name
    _ = l_name
    var l_gameFeature int64 = p_gameFeature
    _ = l_gameFeature
        jm_put_2__hSO__xString_Feature(Feature__sget_hashtable(), l_name, l_gameFeature)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func Feature__m_toString_0(this int64) int64 {
        return jm_getName_0(this)
    return 0
    return 0
}
func Feature__m_getName_0(this int64) int64 {
        return Feature__uget_name(this)
    return 0
    return 0
}


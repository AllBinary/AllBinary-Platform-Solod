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
// jpackage org.allbinary.resources

// jclass KeyValueFactory extends Object
// jfield KeyValueFactory MAP
var KeyValueFactory__sinit int64 = 0
var KeyValueFactory__sv_instance int64 = 0
func KeyValueFactory__sget_instance() int64 {
    KeyValueFactory__clinit()
    return KeyValueFactory__sv_instance
    return 0
}
func KeyValueFactory__sset_instance(v int64) int64 {
    KeyValueFactory__clinit()
    KeyValueFactory__sv_instance = v
    return v
    return 0
}
func KeyValueFactory__clinit() int64 {
    if (KeyValueFactory__sinit != 0) {
        return 0
    }
    KeyValueFactory__sinit = 1
    Object__clinit()
    KeyValueFactory__sv_instance = KeyValueFactory__new_0()
    return 0
    return 0
}
func KeyValueFactory__initFields(this int64) int64 {
    KeyValueFactory__uset_MAP(this, jm_createHashtable_0(StdUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func KeyValueFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return KeyValueFactory__initFields(this)
    return 0
}
func KeyValueFactory__new_0() int64 {
    KeyValueFactory__clinit()
    var this int64 = jnew(jcid_KeyValueFactory, jsize_KeyValueFactory)
    _ = this
    KeyValueFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func KeyValueFactory__s_getInstance_0() int64 {
    KeyValueFactory__clinit()
        return KeyValueFactory__sget_instance()
    return 0
    return 0
}
func KeyValueFactory__m_get_1__pS(this int64, p_key int64) int64 {
    var l_key int64 = p_key
    _ = l_key
        if jt(jnot(jm_containsKey_1__hO__xAny(KeyValueFactory__uget_MAP(this), l_key))) {
            return l_key
        }
        return jm_get_1__hO__xAny(KeyValueFactory__uget_MAP(this), l_key)
    return 0
    return 0
}


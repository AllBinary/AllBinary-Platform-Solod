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
// jpackage org.allbinary.android

// jclass AndroidInfoFactory extends Object
// jfield AndroidInfoFactory version
var AndroidInfoFactory__sinit int64 = 0
var AndroidInfoFactory__sv_instance int64 = 0
func AndroidInfoFactory__sget_instance() int64 {
    AndroidInfoFactory__clinit()
    return AndroidInfoFactory__sv_instance
    return 0
}
func AndroidInfoFactory__sset_instance(v int64) int64 {
    AndroidInfoFactory__clinit()
    AndroidInfoFactory__sv_instance = v
    return v
    return 0
}
func AndroidInfoFactory__clinit() int64 {
    if (AndroidInfoFactory__sinit != 0) {
        return 0
    }
    AndroidInfoFactory__sinit = 1
    Object__clinit()
    AndroidInfoFactory__sv_instance = AndroidInfoFactory__new_0()
    return 0
    return 0
}
func AndroidInfoFactory__initFields(this int64) int64 {
    AndroidInfoFactory__uset_version(this, 8)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func AndroidInfoFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return AndroidInfoFactory__initFields(this)
    return 0
}
func AndroidInfoFactory__new_0() int64 {
    AndroidInfoFactory__clinit()
    var this int64 = jnew(jcid_AndroidInfoFactory, jsize_AndroidInfoFactory)
    _ = this
    AndroidInfoFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AndroidInfoFactory__s_getInstance_0() int64 {
    AndroidInfoFactory__clinit()
        return AndroidInfoFactory__sget_instance()
    return 0
    return 0
}
func AndroidInfoFactory__m_getVersion_0(this int64) int64 {
        return AndroidInfoFactory__uget_version(this)
    return 0
    return 0
}


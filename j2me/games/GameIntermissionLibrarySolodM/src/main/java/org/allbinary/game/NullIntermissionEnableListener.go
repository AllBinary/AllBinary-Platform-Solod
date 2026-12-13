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
// jpackage org.allbinary.game

// jclass NullIntermissionEnableListener extends Object implements IntermissionEnableListenerInterface
var NullIntermissionEnableListener__sinit int64 = 0
var NullIntermissionEnableListener__sv_SINGLETON int64 = 0
func NullIntermissionEnableListener__sget_SINGLETON() int64 {
    NullIntermissionEnableListener__clinit()
    return NullIntermissionEnableListener__sv_SINGLETON
    return 0
}
func NullIntermissionEnableListener__sset_SINGLETON(v int64) int64 {
    NullIntermissionEnableListener__clinit()
    NullIntermissionEnableListener__sv_SINGLETON = v
    return v
    return 0
}
func NullIntermissionEnableListener__clinit() int64 {
    if (NullIntermissionEnableListener__sinit != 0) {
        return 0
    }
    NullIntermissionEnableListener__sinit = 1
    Object__clinit()
    NullIntermissionEnableListener__sv_SINGLETON = NullIntermissionEnableListener__new_0()
    return 0
    return 0
}
func NullIntermissionEnableListener__initFields(this int64) int64 {
    return 0
    return 0
}
func NullIntermissionEnableListener__s_getInstance_0() int64 {
    NullIntermissionEnableListener__clinit()
        return NullIntermissionEnableListener__sget_SINGLETON()
    return 0
    return 0
}
func NullIntermissionEnableListener__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    NullIntermissionEnableListener__initFields(this)
    return 0
    return 0
}
func NullIntermissionEnableListener__new_0() int64 {
    NullIntermissionEnableListener__clinit()
    var this int64 = jnew(jcid_NullIntermissionEnableListener, jsize_NullIntermissionEnableListener)
    _ = this
    NullIntermissionEnableListener__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func NullIntermissionEnableListener__m_notifyIntermission_1__pZ(this int64, p_enable int64) int64 {
    var l_enable int64 = p_enable
    _ = l_enable
    return 0
    return 0
}


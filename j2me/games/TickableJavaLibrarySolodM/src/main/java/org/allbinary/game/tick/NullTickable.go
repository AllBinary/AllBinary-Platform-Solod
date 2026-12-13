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
// jpackage org.allbinary.game.tick

// jclass NullTickable extends Object implements TickableInterface
// jfield NullTickable NAME
var NullTickable__sinit int64 = 0
var NullTickable__sv_SINGLETON int64 = 0
func NullTickable__sget_SINGLETON() int64 {
    NullTickable__clinit()
    return NullTickable__sv_SINGLETON
    return 0
}
func NullTickable__sset_SINGLETON(v int64) int64 {
    NullTickable__clinit()
    NullTickable__sv_SINGLETON = v
    return v
    return 0
}
func NullTickable__clinit() int64 {
    if (NullTickable__sinit != 0) {
        return 0
    }
    NullTickable__sinit = 1
    Object__clinit()
    NullTickable__sv_SINGLETON = NullTickable__new_0()
    return 0
    return 0
}
func NullTickable__initFields(this int64) int64 {
    NullTickable__uset_NAME(this, jr_literal(&jls_30470e01ae62, "NulLTickable"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func NullTickable__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return NullTickable__initFields(this)
    return 0
}
func NullTickable__new_0() int64 {
    NullTickable__clinit()
    var this int64 = jnew(jcid_NullTickable, jsize_NullTickable)
    _ = this
    NullTickable__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func NullTickable__s_getInstance_0() int64 {
    NullTickable__clinit()
        return NullTickable__sget_SINGLETON()
    return 0
    return 0
}
func NullTickable__m_processTick_1__pO(this int64, p_allBinaryLayerManager int64) int64 {
    var l_allBinaryLayerManager int64 = p_allBinaryLayerManager
    _ = l_allBinaryLayerManager
    return 0
    return 0
}
func NullTickable__m_getName_0(this int64) int64 {
        return NullTickable__uget_NAME(this)
    return 0
    return 0
}
var jls_30470e01ae62 int64 = 0


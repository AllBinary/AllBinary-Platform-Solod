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
// jpackage org.allbinary.time

// jclass GameTickTimeDelayHelperFactory extends Object
var GameTickTimeDelayHelperFactory__sinit int64 = 0
var GameTickTimeDelayHelperFactory__sv_instance int64 = 0
func GameTickTimeDelayHelperFactory__sget_instance() int64 {
    GameTickTimeDelayHelperFactory__clinit()
    return GameTickTimeDelayHelperFactory__sv_instance
    return 0
}
func GameTickTimeDelayHelperFactory__sset_instance(v int64) int64 {
    GameTickTimeDelayHelperFactory__clinit()
    GameTickTimeDelayHelperFactory__sv_instance = v
    return v
    return 0
}
func GameTickTimeDelayHelperFactory__clinit() int64 {
    if (GameTickTimeDelayHelperFactory__sinit != 0) {
        return 0
    }
    GameTickTimeDelayHelperFactory__sinit = 1
    Object__clinit()
    GameTickTimeDelayHelperFactory__sv_instance = GameTickTimeDelayHelper__new_1((-1))
    return 0
    return 0
}
func GameTickTimeDelayHelperFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func GameTickTimeDelayHelperFactory__s_getInstance_0() int64 {
    GameTickTimeDelayHelperFactory__clinit()
        return GameTickTimeDelayHelperFactory__sget_instance()
    return 0
    return 0
}
func GameTickTimeDelayHelperFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    GameTickTimeDelayHelperFactory__initFields(this)
    return 0
    return 0
}
func GameTickTimeDelayHelperFactory__new_0() int64 {
    GameTickTimeDelayHelperFactory__clinit()
    var this int64 = jnew(jcid_GameTickTimeDelayHelperFactory, jsize_GameTickTimeDelayHelperFactory)
    _ = this
    GameTickTimeDelayHelperFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}


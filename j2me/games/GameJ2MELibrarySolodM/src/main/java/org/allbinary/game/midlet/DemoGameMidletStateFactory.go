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
// jpackage org.allbinary.game.midlet

// jclass DemoGameMidletStateFactory extends Object
// jfield DemoGameMidletStateFactory NONE START_DEMO START_GAME START_INPUT_MAPPING
var DemoGameMidletStateFactory__sinit int64 = 0
var DemoGameMidletStateFactory__sv_STATE int64 = 0
func DemoGameMidletStateFactory__sget_STATE() int64 {
    DemoGameMidletStateFactory__clinit()
    return DemoGameMidletStateFactory__sv_STATE
    return 0
}
func DemoGameMidletStateFactory__sset_STATE(v int64) int64 {
    DemoGameMidletStateFactory__clinit()
    DemoGameMidletStateFactory__sv_STATE = v
    return v
    return 0
}
func DemoGameMidletStateFactory__clinit() int64 {
    if (DemoGameMidletStateFactory__sinit != 0) {
        return 0
    }
    DemoGameMidletStateFactory__sinit = 1
    Object__clinit()
    DemoGameMidletStateFactory__sv_STATE = DemoGameMidletStateFactory__new_0()
    return 0
    return 0
}
func DemoGameMidletStateFactory__initFields(this int64) int64 {
    DemoGameMidletStateFactory__uset_NONE(this, DemoGameMidletState__new_0())
    if (jexc != 0) {
        return 0
    }
    DemoGameMidletStateFactory__uset_START_DEMO(this, DemoGameMidletState__new_0())
    if (jexc != 0) {
        return 0
    }
    DemoGameMidletStateFactory__uset_START_GAME(this, DemoGameMidletState__new_0())
    if (jexc != 0) {
        return 0
    }
    DemoGameMidletStateFactory__uset_START_INPUT_MAPPING(this, DemoGameMidletState__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func DemoGameMidletStateFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    DemoGameMidletStateFactory__initFields(this)
    return 0
    return 0
}
func DemoGameMidletStateFactory__new_0() int64 {
    DemoGameMidletStateFactory__clinit()
    var this int64 = jnew(jcid_DemoGameMidletStateFactory, jsize_DemoGameMidletStateFactory)
    _ = this
    DemoGameMidletStateFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func DemoGameMidletStateFactory__s_getInstance_0() int64 {
    DemoGameMidletStateFactory__clinit()
        return DemoGameMidletStateFactory__sget_STATE()
    return 0
    return 0
}


// 
// AllBinary Open License Version 1 
// Copyright (c) 2022 AllBinary 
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
// jpackage org.allbinary.canvas

// jclass GameGlobalsFactory extends Object
// jfield GameGlobalsFactory newCanvas newDisplaybleTime point
var GameGlobalsFactory__sinit int64 = 0
var GameGlobalsFactory__sv_instance int64 = 0
func GameGlobalsFactory__sget_instance() int64 {
    GameGlobalsFactory__clinit()
    return GameGlobalsFactory__sv_instance
    return 0
}
func GameGlobalsFactory__sset_instance(v int64) int64 {
    GameGlobalsFactory__clinit()
    GameGlobalsFactory__sv_instance = v
    return v
    return 0
}
func GameGlobalsFactory__clinit() int64 {
    if (GameGlobalsFactory__sinit != 0) {
        return 0
    }
    GameGlobalsFactory__sinit = 1
    Object__clinit()
    GameGlobalsFactory__sv_instance = GameGlobalsFactory__new_0()
    return 0
    return 0
}
func GameGlobalsFactory__initFields(this int64) int64 {
    GameGlobalsFactory__uset_newCanvas(this, 1)
    if (jexc != 0) {
        return 0
    }
    GameGlobalsFactory__uset_newDisplaybleTime(this, Integer__sget_MIN_VALUE())
    if (jexc != 0) {
        return 0
    }
    GameGlobalsFactory__uset_point(this, jgetf_ZERO_ZERO(PointFactory__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GameGlobalsFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return GameGlobalsFactory__initFields(this)
    return 0
}
func GameGlobalsFactory__new_0() int64 {
    GameGlobalsFactory__clinit()
    var this int64 = jnew(jcid_GameGlobalsFactory, jsize_GameGlobalsFactory)
    _ = this
    GameGlobalsFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameGlobalsFactory__s_getInstance_0() int64 {
    GameGlobalsFactory__clinit()
        return GameGlobalsFactory__sget_instance()
    return 0
    return 0
}


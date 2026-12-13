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
// jpackage org.allbinary.animation

// jclass AnimationBehavior extends Object
var AnimationBehavior__sinit int64 = 0
var AnimationBehavior__sv_instance int64 = 0
func AnimationBehavior__sget_instance() int64 {
    AnimationBehavior__clinit()
    return AnimationBehavior__sv_instance
    return 0
}
func AnimationBehavior__sset_instance(v int64) int64 {
    AnimationBehavior__clinit()
    AnimationBehavior__sv_instance = v
    return v
    return 0
}
func AnimationBehavior__clinit() int64 {
    if (AnimationBehavior__sinit != 0) {
        return 0
    }
    AnimationBehavior__sinit = 1
    Object__clinit()
    AnimationBehavior__sv_instance = AnimationBehavior__new_0()
    return 0
    return 0
}
func AnimationBehavior__initFields(this int64) int64 {
    return 0
    return 0
}
func AnimationBehavior__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return AnimationBehavior__initFields(this)
    return 0
}
func AnimationBehavior__new_0() int64 {
    AnimationBehavior__clinit()
    var this int64 = jnew(jcid_AnimationBehavior, jsize_AnimationBehavior)
    _ = this
    AnimationBehavior__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AnimationBehavior__s_getInstance_0() int64 {
    AnimationBehavior__clinit()
        return AnimationBehavior__sget_instance()
    return 0
    return 0
}
func AnimationBehavior__m_reset_0(this int64) int64 {
    return 0
    return 0
}


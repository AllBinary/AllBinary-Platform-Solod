// 
// AllBinary Open License Version 1 
// Copyright (c) 2026 AllBinary 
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
// jpackage org.allbinary.graphics.canvas.transition.progress

// jclass ProgressEndListener extends Object
var ProgressEndListener__sinit int64 = 0
var ProgressEndListener__sv_instance int64 = 0
func ProgressEndListener__sget_instance() int64 {
    ProgressEndListener__clinit()
    return ProgressEndListener__sv_instance
    return 0
}
func ProgressEndListener__sset_instance(v int64) int64 {
    ProgressEndListener__clinit()
    ProgressEndListener__sv_instance = v
    return v
    return 0
}
func ProgressEndListener__clinit() int64 {
    if (ProgressEndListener__sinit != 0) {
        return 0
    }
    ProgressEndListener__sinit = 1
    Object__clinit()
    ProgressEndListener__sv_instance = ProgressEndListener__new_0()
    return 0
    return 0
}
func ProgressEndListener__initFields(this int64) int64 {
    return 0
    return 0
}
func ProgressEndListener__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return ProgressEndListener__initFields(this)
    return 0
}
func ProgressEndListener__new_0() int64 {
    ProgressEndListener__clinit()
    var this int64 = jnew(jcid_ProgressEndListener, jsize_ProgressEndListener)
    _ = this
    ProgressEndListener__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ProgressEndListener__m_onEndEvent_0(this int64) int64 {
    return 0
    return 0
}


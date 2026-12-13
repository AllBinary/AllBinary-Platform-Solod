// 
// AllBinary Open License Version 1 
// Copyright (c) 2025 AllBinary 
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
// jpackage org.allbinary.animation.text

// jclass TextChangeListener extends Object
var TextChangeListener__sinit int64 = 0
var TextChangeListener__sv_instance int64 = 0
func TextChangeListener__sget_instance() int64 {
    TextChangeListener__clinit()
    return TextChangeListener__sv_instance
    return 0
}
func TextChangeListener__sset_instance(v int64) int64 {
    TextChangeListener__clinit()
    TextChangeListener__sv_instance = v
    return v
    return 0
}
func TextChangeListener__clinit() int64 {
    if (TextChangeListener__sinit != 0) {
        return 0
    }
    TextChangeListener__sinit = 1
    Object__clinit()
    TextChangeListener__sv_instance = TextChangeListener__new_0()
    return 0
    return 0
}
func TextChangeListener__initFields(this int64) int64 {
    return 0
    return 0
}
func TextChangeListener__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return TextChangeListener__initFields(this)
    return 0
}
func TextChangeListener__new_0() int64 {
    TextChangeListener__clinit()
    var this int64 = jnew(jcid_TextChangeListener, jsize_TextChangeListener)
    _ = this
    TextChangeListener__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func TextChangeListener__s_getInstance_0() int64 {
    TextChangeListener__clinit()
        return TextChangeListener__sget_instance()
    return 0
    return 0
}
func TextChangeListener__m_onMeasure_0(this int64) int64 {
    return 0
    return 0
}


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
// jpackage org.allbinary.input.motion.button

// jclass TouchButtonReverseResource extends TouchButtonResource
var TouchButtonReverseResource__sinit int64 = 0
var TouchButtonReverseResource__sv_instance int64 = 0
func TouchButtonReverseResource__sget_instance() int64 {
    TouchButtonReverseResource__clinit()
    return TouchButtonReverseResource__sv_instance
    return 0
}
func TouchButtonReverseResource__sset_instance(v int64) int64 {
    TouchButtonReverseResource__clinit()
    TouchButtonReverseResource__sv_instance = v
    return v
    return 0
}
func TouchButtonReverseResource__clinit() int64 {
    if (TouchButtonReverseResource__sinit != 0) {
        return 0
    }
    TouchButtonReverseResource__sinit = 1
    TouchButtonResource__clinit()
    TouchButtonReverseResource__sv_instance = TouchButtonReverseResource__new_0()
    return 0
    return 0
}
func TouchButtonReverseResource__initFields(this int64) int64 {
    return 0
    return 0
}
func TouchButtonReverseResource__s_getInstance_0() int64 {
    TouchButtonReverseResource__clinit()
        return TouchButtonReverseResource__sget_instance()
    return 0
    return 0
}
func TouchButtonReverseResource__init_0(this int64) int64 {
        TouchButtonResource__init_2(this, jr_literal(&jls_fbdff41510e9, "/touch_button_reverse_64_by_64.png"), jr_literal(&jls_d888efbd1144, "/touch_button_reverse_hint_64_by_64.png"))
        if (jexc != 0) {
    return 0
    }
        TouchButtonReverseResource__initFields(this)
    return 0
    return 0
}
func TouchButtonReverseResource__new_0() int64 {
    TouchButtonReverseResource__clinit()
    var this int64 = jnew(jcid_TouchButtonReverseResource, jsize_TouchButtonReverseResource)
    _ = this
    TouchButtonReverseResource__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_fbdff41510e9 int64 = 0
var jls_d888efbd1144 int64 = 0


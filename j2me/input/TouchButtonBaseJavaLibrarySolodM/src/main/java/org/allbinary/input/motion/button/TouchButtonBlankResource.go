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

// jclass TouchButtonBlankResource extends TouchButtonResource
var TouchButtonBlankResource__sinit int64 = 0
var TouchButtonBlankResource__sv_instance int64 = 0
func TouchButtonBlankResource__sget_instance() int64 {
    TouchButtonBlankResource__clinit()
    return TouchButtonBlankResource__sv_instance
    return 0
}
func TouchButtonBlankResource__sset_instance(v int64) int64 {
    TouchButtonBlankResource__clinit()
    TouchButtonBlankResource__sv_instance = v
    return v
    return 0
}
func TouchButtonBlankResource__clinit() int64 {
    if (TouchButtonBlankResource__sinit != 0) {
        return 0
    }
    TouchButtonBlankResource__sinit = 1
    TouchButtonResource__clinit()
    TouchButtonBlankResource__sv_instance = TouchButtonBlankResource__new_0()
    return 0
    return 0
}
func TouchButtonBlankResource__initFields(this int64) int64 {
    return 0
    return 0
}
func TouchButtonBlankResource__s_getInstance_0() int64 {
    TouchButtonBlankResource__clinit()
        return TouchButtonBlankResource__sget_instance()
    return 0
    return 0
}
func TouchButtonBlankResource__init_0(this int64) int64 {
        TouchButtonResource__init_2(this, jr_literal(&jls_7b44b14f9518, "/touch_button_64_by_64.png"), jr_literal(&jls_d5e32364f67d, "/touch_button_hint_64_by_64.png"))
        if (jexc != 0) {
    return 0
    }
        TouchButtonBlankResource__initFields(this)
    return 0
    return 0
}
func TouchButtonBlankResource__new_0() int64 {
    TouchButtonBlankResource__clinit()
    var this int64 = jnew(jcid_TouchButtonBlankResource, jsize_TouchButtonBlankResource)
    _ = this
    TouchButtonBlankResource__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_7b44b14f9518 int64 = 0
var jls_d5e32364f67d int64 = 0


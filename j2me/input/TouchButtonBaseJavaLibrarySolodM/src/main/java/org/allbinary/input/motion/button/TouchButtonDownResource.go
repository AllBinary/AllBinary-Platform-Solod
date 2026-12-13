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

// jclass TouchButtonDownResource extends TouchButtonResource
var TouchButtonDownResource__sinit int64 = 0
var TouchButtonDownResource__sv_instance int64 = 0
func TouchButtonDownResource__sget_instance() int64 {
    TouchButtonDownResource__clinit()
    return TouchButtonDownResource__sv_instance
    return 0
}
func TouchButtonDownResource__sset_instance(v int64) int64 {
    TouchButtonDownResource__clinit()
    TouchButtonDownResource__sv_instance = v
    return v
    return 0
}
func TouchButtonDownResource__clinit() int64 {
    if (TouchButtonDownResource__sinit != 0) {
        return 0
    }
    TouchButtonDownResource__sinit = 1
    TouchButtonResource__clinit()
    TouchButtonDownResource__sv_instance = TouchButtonDownResource__new_0()
    return 0
    return 0
}
func TouchButtonDownResource__initFields(this int64) int64 {
    return 0
    return 0
}
func TouchButtonDownResource__s_getInstance_0() int64 {
    TouchButtonDownResource__clinit()
        return TouchButtonDownResource__sget_instance()
    return 0
    return 0
}
func TouchButtonDownResource__init_0(this int64) int64 {
        TouchButtonResource__init_2(this, jr_literal(&jls_91e9ccfe19c9, "/touch_button_down_arrow_64_by_64.png"), jr_literal(&jls_cf4152bf9868, "/touch_button_down_arrow_hint_64_by_64.png"))
        if (jexc != 0) {
    return 0
    }
        TouchButtonDownResource__initFields(this)
    return 0
    return 0
}
func TouchButtonDownResource__new_0() int64 {
    TouchButtonDownResource__clinit()
    var this int64 = jnew(jcid_TouchButtonDownResource, jsize_TouchButtonDownResource)
    _ = this
    TouchButtonDownResource__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_91e9ccfe19c9 int64 = 0
var jls_cf4152bf9868 int64 = 0


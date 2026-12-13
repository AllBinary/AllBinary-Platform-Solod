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

// jclass TouchButtonStrafeLeftResource extends TouchButtonResource
var TouchButtonStrafeLeftResource__sinit int64 = 0
var TouchButtonStrafeLeftResource__sv_instance int64 = 0
func TouchButtonStrafeLeftResource__sget_instance() int64 {
    TouchButtonStrafeLeftResource__clinit()
    return TouchButtonStrafeLeftResource__sv_instance
    return 0
}
func TouchButtonStrafeLeftResource__sset_instance(v int64) int64 {
    TouchButtonStrafeLeftResource__clinit()
    TouchButtonStrafeLeftResource__sv_instance = v
    return v
    return 0
}
func TouchButtonStrafeLeftResource__clinit() int64 {
    if (TouchButtonStrafeLeftResource__sinit != 0) {
        return 0
    }
    TouchButtonStrafeLeftResource__sinit = 1
    TouchButtonResource__clinit()
    TouchButtonStrafeLeftResource__sv_instance = TouchButtonStrafeLeftResource__new_0()
    return 0
    return 0
}
func TouchButtonStrafeLeftResource__initFields(this int64) int64 {
    return 0
    return 0
}
func TouchButtonStrafeLeftResource__s_getInstance_0() int64 {
    TouchButtonStrafeLeftResource__clinit()
        return TouchButtonStrafeLeftResource__sget_instance()
    return 0
    return 0
}
func TouchButtonStrafeLeftResource__init_0(this int64) int64 {
        TouchButtonResource__init_2(this, jr_literal(&jls_c366267fb231, "/touch_button_strafe_left_arrow_64_by_64.png"), jr_literal(&jls_c70ab5b9342f, "/touch_button_strafe_left_arrow_hint_64_by_64.png"))
        if (jexc != 0) {
    return 0
    }
        TouchButtonStrafeLeftResource__initFields(this)
    return 0
    return 0
}
func TouchButtonStrafeLeftResource__new_0() int64 {
    TouchButtonStrafeLeftResource__clinit()
    var this int64 = jnew(jcid_TouchButtonStrafeLeftResource, jsize_TouchButtonStrafeLeftResource)
    _ = this
    TouchButtonStrafeLeftResource__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_c366267fb231 int64 = 0
var jls_c70ab5b9342f int64 = 0


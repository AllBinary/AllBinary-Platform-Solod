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

// jclass TouchButtonStrafeRightResource extends TouchButtonResource
var TouchButtonStrafeRightResource__sinit int64 = 0
var TouchButtonStrafeRightResource__sv_instance int64 = 0
func TouchButtonStrafeRightResource__sget_instance() int64 {
    TouchButtonStrafeRightResource__clinit()
    return TouchButtonStrafeRightResource__sv_instance
    return 0
}
func TouchButtonStrafeRightResource__sset_instance(v int64) int64 {
    TouchButtonStrafeRightResource__clinit()
    TouchButtonStrafeRightResource__sv_instance = v
    return v
    return 0
}
func TouchButtonStrafeRightResource__clinit() int64 {
    if (TouchButtonStrafeRightResource__sinit != 0) {
        return 0
    }
    TouchButtonStrafeRightResource__sinit = 1
    TouchButtonResource__clinit()
    TouchButtonStrafeRightResource__sv_instance = TouchButtonStrafeRightResource__new_0()
    return 0
    return 0
}
func TouchButtonStrafeRightResource__initFields(this int64) int64 {
    return 0
    return 0
}
func TouchButtonStrafeRightResource__s_getInstance_0() int64 {
    TouchButtonStrafeRightResource__clinit()
        return TouchButtonStrafeRightResource__sget_instance()
    return 0
    return 0
}
func TouchButtonStrafeRightResource__init_0(this int64) int64 {
        TouchButtonResource__init_2(this, jr_literal(&jls_ad2cc519287d, "/touch_button_strafe_right_arrow_64_by_64.png"), jr_literal(&jls_21f3ac7f98ad, "/touch_button_strafe_right_arrow_hint_64_by_64.png"))
        if (jexc != 0) {
    return 0
    }
        TouchButtonStrafeRightResource__initFields(this)
    return 0
    return 0
}
func TouchButtonStrafeRightResource__new_0() int64 {
    TouchButtonStrafeRightResource__clinit()
    var this int64 = jnew(jcid_TouchButtonStrafeRightResource, jsize_TouchButtonStrafeRightResource)
    _ = this
    TouchButtonStrafeRightResource__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_ad2cc519287d int64 = 0
var jls_21f3ac7f98ad int64 = 0


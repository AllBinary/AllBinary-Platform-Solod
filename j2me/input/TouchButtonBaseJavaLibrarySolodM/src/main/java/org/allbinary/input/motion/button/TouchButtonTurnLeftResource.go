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

// jclass TouchButtonTurnLeftResource extends TouchButtonResource
var TouchButtonTurnLeftResource__sinit int64 = 0
var TouchButtonTurnLeftResource__sv_instance int64 = 0
func TouchButtonTurnLeftResource__sget_instance() int64 {
    TouchButtonTurnLeftResource__clinit()
    return TouchButtonTurnLeftResource__sv_instance
    return 0
}
func TouchButtonTurnLeftResource__sset_instance(v int64) int64 {
    TouchButtonTurnLeftResource__clinit()
    TouchButtonTurnLeftResource__sv_instance = v
    return v
    return 0
}
func TouchButtonTurnLeftResource__clinit() int64 {
    if (TouchButtonTurnLeftResource__sinit != 0) {
        return 0
    }
    TouchButtonTurnLeftResource__sinit = 1
    TouchButtonResource__clinit()
    TouchButtonTurnLeftResource__sv_instance = TouchButtonTurnLeftResource__new_0()
    return 0
    return 0
}
func TouchButtonTurnLeftResource__initFields(this int64) int64 {
    return 0
    return 0
}
func TouchButtonTurnLeftResource__s_getInstance_0() int64 {
    TouchButtonTurnLeftResource__clinit()
        return TouchButtonTurnLeftResource__sget_instance()
    return 0
    return 0
}
func TouchButtonTurnLeftResource__init_0(this int64) int64 {
        TouchButtonResource__init_2(this, jr_literal(&jls_9a878741aeaa, "/touch_button_turn_left_arrow_64_by_64.png"), jr_literal(&jls_c9b5318c1eb0, "/touch_button_turn_left_arrow_hint_64_by_64.png"))
        if (jexc != 0) {
    return 0
    }
        TouchButtonTurnLeftResource__initFields(this)
    return 0
    return 0
}
func TouchButtonTurnLeftResource__new_0() int64 {
    TouchButtonTurnLeftResource__clinit()
    var this int64 = jnew(jcid_TouchButtonTurnLeftResource, jsize_TouchButtonTurnLeftResource)
    _ = this
    TouchButtonTurnLeftResource__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_9a878741aeaa int64 = 0
var jls_c9b5318c1eb0 int64 = 0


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

// jclass TouchButtonFireResource extends TouchButtonResource
var TouchButtonFireResource__sinit int64 = 0
var TouchButtonFireResource__sv_instance int64 = 0
func TouchButtonFireResource__sget_instance() int64 {
    TouchButtonFireResource__clinit()
    return TouchButtonFireResource__sv_instance
    return 0
}
func TouchButtonFireResource__sset_instance(v int64) int64 {
    TouchButtonFireResource__clinit()
    TouchButtonFireResource__sv_instance = v
    return v
    return 0
}
func TouchButtonFireResource__clinit() int64 {
    if (TouchButtonFireResource__sinit != 0) {
        return 0
    }
    TouchButtonFireResource__sinit = 1
    TouchButtonResource__clinit()
    TouchButtonFireResource__sv_instance = TouchButtonFireResource__new_0()
    return 0
    return 0
}
func TouchButtonFireResource__initFields(this int64) int64 {
    return 0
    return 0
}
func TouchButtonFireResource__s_getInstance_0() int64 {
    TouchButtonFireResource__clinit()
        return TouchButtonFireResource__sget_instance()
    return 0
    return 0
}
func TouchButtonFireResource__init_0(this int64) int64 {
        TouchButtonResource__init_2(this, jr_literal(&jls_d094eecdc13c, "/touch_button_fire_64_by_64.png"), jr_literal(&jls_d9d6eef90654, "/touch_button_fire_hint_64_by_64.png"))
        if (jexc != 0) {
    return 0
    }
        TouchButtonFireResource__initFields(this)
    return 0
    return 0
}
func TouchButtonFireResource__new_0() int64 {
    TouchButtonFireResource__clinit()
    var this int64 = jnew(jcid_TouchButtonFireResource, jsize_TouchButtonFireResource)
    _ = this
    TouchButtonFireResource__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_d094eecdc13c int64 = 0
var jls_d9d6eef90654 int64 = 0


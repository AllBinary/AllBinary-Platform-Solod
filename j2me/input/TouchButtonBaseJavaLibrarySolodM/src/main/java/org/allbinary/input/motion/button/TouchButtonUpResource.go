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

// jclass TouchButtonUpResource extends TouchButtonResource
var TouchButtonUpResource__sinit int64 = 0
var TouchButtonUpResource__sv_instance int64 = 0
func TouchButtonUpResource__sget_instance() int64 {
    TouchButtonUpResource__clinit()
    return TouchButtonUpResource__sv_instance
    return 0
}
func TouchButtonUpResource__sset_instance(v int64) int64 {
    TouchButtonUpResource__clinit()
    TouchButtonUpResource__sv_instance = v
    return v
    return 0
}
func TouchButtonUpResource__clinit() int64 {
    if (TouchButtonUpResource__sinit != 0) {
        return 0
    }
    TouchButtonUpResource__sinit = 1
    TouchButtonResource__clinit()
    TouchButtonUpResource__sv_instance = TouchButtonUpResource__new_0()
    return 0
    return 0
}
func TouchButtonUpResource__initFields(this int64) int64 {
    return 0
    return 0
}
func TouchButtonUpResource__s_getInstance_0() int64 {
    TouchButtonUpResource__clinit()
        return TouchButtonUpResource__sget_instance()
    return 0
    return 0
}
func TouchButtonUpResource__init_0(this int64) int64 {
        TouchButtonResource__init_2(this, jr_literal(&jls_3f9932f764af, "/touch_button_up_arrow_64_by_64.png"), jr_literal(&jls_68f0ac59beb6, "/touch_button_up_arrow_hint_64_by_64.png"))
        if (jexc != 0) {
    return 0
    }
        TouchButtonUpResource__initFields(this)
    return 0
    return 0
}
func TouchButtonUpResource__new_0() int64 {
    TouchButtonUpResource__clinit()
    var this int64 = jnew(jcid_TouchButtonUpResource, jsize_TouchButtonUpResource)
    _ = this
    TouchButtonUpResource__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_3f9932f764af int64 = 0
var jls_68f0ac59beb6 int64 = 0


// 
// AllBinary Open License Version 1 
// Copyright (c) 2007 AllBinary 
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
// jpackage org.allbinary.game.input.resource

// jclass TouchButtonDowngradeResource extends TouchButtonResource
var TouchButtonDowngradeResource__sinit int64 = 0
var TouchButtonDowngradeResource__sv_instance int64 = 0
func TouchButtonDowngradeResource__sget_instance() int64 {
    TouchButtonDowngradeResource__clinit()
    return TouchButtonDowngradeResource__sv_instance
    return 0
}
func TouchButtonDowngradeResource__sset_instance(v int64) int64 {
    TouchButtonDowngradeResource__clinit()
    TouchButtonDowngradeResource__sv_instance = v
    return v
    return 0
}
func TouchButtonDowngradeResource__clinit() int64 {
    if (TouchButtonDowngradeResource__sinit != 0) {
        return 0
    }
    TouchButtonDowngradeResource__sinit = 1
    TouchButtonResource__clinit()
    TouchButtonDowngradeResource__sv_instance = TouchButtonDowngradeResource__new_0()
    return 0
    return 0
}
func TouchButtonDowngradeResource__initFields(this int64) int64 {
    return 0
    return 0
}
func TouchButtonDowngradeResource__s_getInstance_0() int64 {
    TouchButtonDowngradeResource__clinit()
        return TouchButtonDowngradeResource__sget_instance()
    return 0
    return 0
}
func TouchButtonDowngradeResource__init_0(this int64) int64 {
        TouchButtonResource__init_2(this, jr_literal(&jls_1b6ebfdfd53c, "/touch_button_downgrade_64_by_64.png"), jr_literal(&jls_a9338960fbbb, "/touch_button_downgrade_hint_64_by_64.png"))
        if (jexc != 0) {
    return 0
    }
        TouchButtonDowngradeResource__initFields(this)
    return 0
    return 0
}
func TouchButtonDowngradeResource__new_0() int64 {
    TouchButtonDowngradeResource__clinit()
    var this int64 = jnew(jcid_TouchButtonDowngradeResource, jsize_TouchButtonDowngradeResource)
    _ = this
    TouchButtonDowngradeResource__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_1b6ebfdfd53c int64 = 0
var jls_a9338960fbbb int64 = 0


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

// jclass TouchButtonUpgradeResource extends TouchButtonResource
var TouchButtonUpgradeResource__sinit int64 = 0
var TouchButtonUpgradeResource__sv_instance int64 = 0
func TouchButtonUpgradeResource__sget_instance() int64 {
    TouchButtonUpgradeResource__clinit()
    return TouchButtonUpgradeResource__sv_instance
    return 0
}
func TouchButtonUpgradeResource__sset_instance(v int64) int64 {
    TouchButtonUpgradeResource__clinit()
    TouchButtonUpgradeResource__sv_instance = v
    return v
    return 0
}
func TouchButtonUpgradeResource__clinit() int64 {
    if (TouchButtonUpgradeResource__sinit != 0) {
        return 0
    }
    TouchButtonUpgradeResource__sinit = 1
    TouchButtonResource__clinit()
    TouchButtonUpgradeResource__sv_instance = TouchButtonUpgradeResource__new_0()
    return 0
    return 0
}
func TouchButtonUpgradeResource__initFields(this int64) int64 {
    return 0
    return 0
}
func TouchButtonUpgradeResource__s_getInstance_0() int64 {
    TouchButtonUpgradeResource__clinit()
        return TouchButtonUpgradeResource__sget_instance()
    return 0
    return 0
}
func TouchButtonUpgradeResource__init_0(this int64) int64 {
        TouchButtonResource__init_2(this, jr_literal(&jls_e947e898fe07, "/touch_button_upgrade_64_by_64.png"), jr_literal(&jls_70d543084a00, "/touch_button_upgrade_hint_64_by_64.png"))
        if (jexc != 0) {
    return 0
    }
        TouchButtonUpgradeResource__initFields(this)
    return 0
    return 0
}
func TouchButtonUpgradeResource__new_0() int64 {
    TouchButtonUpgradeResource__clinit()
    var this int64 = jnew(jcid_TouchButtonUpgradeResource, jsize_TouchButtonUpgradeResource)
    _ = this
    TouchButtonUpgradeResource__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_e947e898fe07 int64 = 0
var jls_70d543084a00 int64 = 0


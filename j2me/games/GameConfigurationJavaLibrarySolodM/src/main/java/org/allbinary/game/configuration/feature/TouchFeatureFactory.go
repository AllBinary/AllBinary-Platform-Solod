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
// jpackage org.allbinary.game.configuration.feature

// jclass TouchFeatureFactory extends Object
// jfield TouchFeatureFactory TOUCH_ENABLED SHOW_SCREEN_BUTTONS AUTO_HIDE_SHOW_SCREEN_BUTTONS HIDE_SCREEN_BUTTONS
var TouchFeatureFactory__sinit int64 = 0
var TouchFeatureFactory__sv_instance int64 = 0
func TouchFeatureFactory__sget_instance() int64 {
    TouchFeatureFactory__clinit()
    return TouchFeatureFactory__sv_instance
    return 0
}
func TouchFeatureFactory__sset_instance(v int64) int64 {
    TouchFeatureFactory__clinit()
    TouchFeatureFactory__sv_instance = v
    return v
    return 0
}
func TouchFeatureFactory__clinit() int64 {
    if (TouchFeatureFactory__sinit != 0) {
        return 0
    }
    TouchFeatureFactory__sinit = 1
    Object__clinit()
    TouchFeatureFactory__sv_instance = TouchFeatureFactory__new_0()
    return 0
    return 0
}
func TouchFeatureFactory__initFields(this int64) int64 {
    TouchFeatureFactory__uset_TOUCH_ENABLED(this, TouchFeature__new_1(jr_literal(&jls_eeb597ffd03c, "Touch Enabled")))
    if (jexc != 0) {
        return 0
    }
    TouchFeatureFactory__uset_SHOW_SCREEN_BUTTONS(this, TouchFeature__new_1(jr_literal(&jls_b7e13e97226a, "Show")))
    if (jexc != 0) {
        return 0
    }
    TouchFeatureFactory__uset_AUTO_HIDE_SHOW_SCREEN_BUTTONS(this, TouchFeature__new_1(jr_literal(&jls_014ce0e9bea8, "Auto Hide (One Level)")))
    if (jexc != 0) {
        return 0
    }
    TouchFeatureFactory__uset_HIDE_SCREEN_BUTTONS(this, TouchFeature__new_1(jr_literal(&jls_0108590b0ed5, "Hide")))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func TouchFeatureFactory__s_getInstance_0() int64 {
    TouchFeatureFactory__clinit()
        return TouchFeatureFactory__sget_instance()
    return 0
    return 0
}
func TouchFeatureFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    TouchFeatureFactory__initFields(this)
    return 0
    return 0
}
func TouchFeatureFactory__new_0() int64 {
    TouchFeatureFactory__clinit()
    var this int64 = jnew(jcid_TouchFeatureFactory, jsize_TouchFeatureFactory)
    _ = this
    TouchFeatureFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_eeb597ffd03c int64 = 0
var jls_b7e13e97226a int64 = 0
var jls_014ce0e9bea8 int64 = 0
var jls_0108590b0ed5 int64 = 0


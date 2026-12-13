// 
// AllBinary Open License Version 1 
// Copyright (c) 2026 AllBinary 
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
// jpackage org.allbinary.animation

// jclass ShapeTypeFactory extends Object
// jfield ShapeTypeFactory KEY_LINE KEY_CIRCLE KEY_RECTANGLE KEY_RECT LINE CIRCLE RECTANGLE
var ShapeTypeFactory__sinit int64 = 0
var ShapeTypeFactory__sv_instance int64 = 0
func ShapeTypeFactory__sget_instance() int64 {
    ShapeTypeFactory__clinit()
    return ShapeTypeFactory__sv_instance
    return 0
}
func ShapeTypeFactory__sset_instance(v int64) int64 {
    ShapeTypeFactory__clinit()
    ShapeTypeFactory__sv_instance = v
    return v
    return 0
}
func ShapeTypeFactory__clinit() int64 {
    if (ShapeTypeFactory__sinit != 0) {
        return 0
    }
    ShapeTypeFactory__sinit = 1
    Object__clinit()
    ShapeTypeFactory__sv_instance = ShapeTypeFactory__new_0()
    return 0
    return 0
}
func ShapeTypeFactory__initFields(this int64) int64 {
    ShapeTypeFactory__uset_KEY_LINE(this, jr_literal(&jls_1e1880cb00e9, "line"))
    if (jexc != 0) {
        return 0
    }
    ShapeTypeFactory__uset_KEY_CIRCLE(this, jr_literal(&jls_ff5fd041f871, "circle"))
    if (jexc != 0) {
        return 0
    }
    ShapeTypeFactory__uset_KEY_RECTANGLE(this, jr_literal(&jls_d957182908c5, "rectangle"))
    if (jexc != 0) {
        return 0
    }
    ShapeTypeFactory__uset_KEY_RECT(this, jr_literal(&jls_c39dac49818a, "rect"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ShapeTypeFactory__s_getInstance_0() int64 {
    ShapeTypeFactory__clinit()
        return ShapeTypeFactory__sget_instance()
    return 0
    return 0
}
func ShapeTypeFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    ShapeTypeFactory__initFields(this)
        ShapeTypeFactory__uset_LINE(this, ShapeType__new_1(ShapeTypeFactory__uget_KEY_LINE(this)))
        if (jexc != 0) {
    return 0
    }
        ShapeTypeFactory__uset_CIRCLE(this, ShapeType__new_1(ShapeTypeFactory__uget_KEY_CIRCLE(this)))
        if (jexc != 0) {
    return 0
    }
        ShapeTypeFactory__uset_RECTANGLE(this, ShapeType__new_1(ShapeTypeFactory__uget_KEY_RECTANGLE(this)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ShapeTypeFactory__new_0() int64 {
    ShapeTypeFactory__clinit()
    var this int64 = jnew(jcid_ShapeTypeFactory, jsize_ShapeTypeFactory)
    _ = this
    ShapeTypeFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_1e1880cb00e9 int64 = 0
var jls_ff5fd041f871 int64 = 0
var jls_d957182908c5 int64 = 0
var jls_c39dac49818a int64 = 0


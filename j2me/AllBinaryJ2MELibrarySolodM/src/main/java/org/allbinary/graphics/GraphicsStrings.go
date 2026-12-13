// 
// AllBinary Open License Version 1 
// Copyright (c) 2025 AllBinary 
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
// jpackage org.allbinary.graphics

// jclass GraphicsStrings extends Object
// jfield GraphicsStrings ANIMATION ANGLE MOVEMENT_ANGLE ROTATION OPACITY HTML WIDTH HEIGHT
var GraphicsStrings__sinit int64 = 0
var GraphicsStrings__sv_instance int64 = 0
func GraphicsStrings__sget_instance() int64 {
    GraphicsStrings__clinit()
    return GraphicsStrings__sv_instance
    return 0
}
func GraphicsStrings__sset_instance(v int64) int64 {
    GraphicsStrings__clinit()
    GraphicsStrings__sv_instance = v
    return v
    return 0
}
func GraphicsStrings__clinit() int64 {
    if (GraphicsStrings__sinit != 0) {
        return 0
    }
    GraphicsStrings__sinit = 1
    Object__clinit()
    GraphicsStrings__sv_instance = GraphicsStrings__new_0()
    return 0
    return 0
}
func GraphicsStrings__initFields(this int64) int64 {
    GraphicsStrings__uset_ANIMATION(this, jr_literal(&jls_5518c8d3d9b2, "animation"))
    if (jexc != 0) {
        return 0
    }
    GraphicsStrings__uset_ANGLE(this, jr_literal(&jls_1d2fc122adb0, "angle"))
    if (jexc != 0) {
        return 0
    }
    GraphicsStrings__uset_MOVEMENT_ANGLE(this, jr_literal(&jls_c49df352841f, "movement_angle"))
    if (jexc != 0) {
        return 0
    }
    GraphicsStrings__uset_ROTATION(this, jr_literal(&jls_efa32d6cad22, "rotation"))
    if (jexc != 0) {
        return 0
    }
    GraphicsStrings__uset_OPACITY(this, jr_literal(&jls_29fa9a37b25c, "opacity"))
    if (jexc != 0) {
        return 0
    }
    GraphicsStrings__uset_HTML(this, jr_literal(&jls_877177f5bd2c, "HTML"))
    if (jexc != 0) {
        return 0
    }
    GraphicsStrings__uset_WIDTH(this, jr_literal(&jls_5a9b3a0a0555, "width"))
    if (jexc != 0) {
        return 0
    }
    GraphicsStrings__uset_HEIGHT(this, jr_literal(&jls_c36cb6d1b635, "height"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GraphicsStrings__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return GraphicsStrings__initFields(this)
    return 0
}
func GraphicsStrings__new_0() int64 {
    GraphicsStrings__clinit()
    var this int64 = jnew(jcid_GraphicsStrings, jsize_GraphicsStrings)
    _ = this
    GraphicsStrings__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GraphicsStrings__s_getInstance_0() int64 {
    GraphicsStrings__clinit()
        return GraphicsStrings__sget_instance()
    return 0
    return 0
}
var jls_5518c8d3d9b2 int64 = 0
var jls_1d2fc122adb0 int64 = 0
var jls_c49df352841f int64 = 0
var jls_efa32d6cad22 int64 = 0
var jls_29fa9a37b25c int64 = 0
var jls_877177f5bd2c int64 = 0
var jls_5a9b3a0a0555 int64 = 0
var jls_c36cb6d1b635 int64 = 0


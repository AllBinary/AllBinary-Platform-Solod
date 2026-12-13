// 
// AllBinary Open License Version 1 
// Copyright (c) 2022 AllBinary 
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
// jpackage org.allbinary.graphics.opengles.renderer

// jclass RendererStrings extends Object
// jfield RendererStrings ON_SURFACE_CREATED ON_SURFACE_CHANGED ON_DRAW_FRAME ON_DRAW_FRAME_THREED ON_DRAW_FRAME_2D
var RendererStrings__sinit int64 = 0
var RendererStrings__sv_instance int64 = 0
func RendererStrings__sget_instance() int64 {
    RendererStrings__clinit()
    return RendererStrings__sv_instance
    return 0
}
func RendererStrings__sset_instance(v int64) int64 {
    RendererStrings__clinit()
    RendererStrings__sv_instance = v
    return v
    return 0
}
func RendererStrings__clinit() int64 {
    if (RendererStrings__sinit != 0) {
        return 0
    }
    RendererStrings__sinit = 1
    Object__clinit()
    RendererStrings__sv_instance = RendererStrings__new_0()
    return 0
    return 0
}
func RendererStrings__initFields(this int64) int64 {
    RendererStrings__uset_ON_SURFACE_CREATED(this, jr_literal(&jls_f1cd2c85c16f, "onSurfaceCreated"))
    if (jexc != 0) {
        return 0
    }
    RendererStrings__uset_ON_SURFACE_CHANGED(this, jr_literal(&jls_94fd237eaffb, "onSurfaceChanged"))
    if (jexc != 0) {
        return 0
    }
    RendererStrings__uset_ON_DRAW_FRAME(this, jr_literal(&jls_c9e7c031b9bc, "onDrawFrame"))
    if (jexc != 0) {
        return 0
    }
    RendererStrings__uset_ON_DRAW_FRAME_THREED(this, jr_literal(&jls_c1b4585fb723, "onDrawFrameThreed"))
    if (jexc != 0) {
        return 0
    }
    RendererStrings__uset_ON_DRAW_FRAME_2D(this, jr_literal(&jls_7df2ac9e47d8, "onDrawFrame2d"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func RendererStrings__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return RendererStrings__initFields(this)
    return 0
}
func RendererStrings__new_0() int64 {
    RendererStrings__clinit()
    var this int64 = jnew(jcid_RendererStrings, jsize_RendererStrings)
    _ = this
    RendererStrings__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func RendererStrings__s_getInstance_0() int64 {
    RendererStrings__clinit()
        return RendererStrings__sget_instance()
    return 0
    return 0
}
var jls_f1cd2c85c16f int64 = 0
var jls_94fd237eaffb int64 = 0
var jls_c9e7c031b9bc int64 = 0
var jls_c1b4585fb723 int64 = 0
var jls_7df2ac9e47d8 int64 = 0


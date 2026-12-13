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
// jpackage org.allbinary.graphics.displayable

// jclass CanvasStrings extends Object
// jfield CanvasStrings CONSTRUCTOR PAUSE UN_PAUSE SET_FULL_SCREEN_MODE SIZE_CHANGED SCALED_IMAGES PAINT ON_DISPLAY_CHANGE_EVENT UPDATE_MEASUREMENT FD_WIDTH FD_HEIGHT EMPTY_CHILD_NAME_LIST ABOUT OPTIONS FONT_ATLAS OBJ_MODEL MD2_MODEL _PNG
var CanvasStrings__sinit int64 = 0
var CanvasStrings__sv_instance int64 = 0
func CanvasStrings__sget_instance() int64 {
    CanvasStrings__clinit()
    return CanvasStrings__sv_instance
    return 0
}
func CanvasStrings__sset_instance(v int64) int64 {
    CanvasStrings__clinit()
    CanvasStrings__sv_instance = v
    return v
    return 0
}
func CanvasStrings__clinit() int64 {
    if (CanvasStrings__sinit != 0) {
        return 0
    }
    CanvasStrings__sinit = 1
    Object__clinit()
    CanvasStrings__sv_instance = CanvasStrings__new_0()
    return 0
    return 0
}
func CanvasStrings__initFields(this int64) int64 {
    CanvasStrings__uset_CONSTRUCTOR(this, jr_literal(&jls_a2bd951e0544, "MyCanvas::MyCanvas"))
    if (jexc != 0) {
        return 0
    }
    CanvasStrings__uset_PAUSE(this, jr_literal(&jls_383e0de52f7e, "MyCanvas::pause"))
    if (jexc != 0) {
        return 0
    }
    CanvasStrings__uset_UN_PAUSE(this, jr_literal(&jls_7fd09c568d5d, "MyCanvas::unPause"))
    if (jexc != 0) {
        return 0
    }
    CanvasStrings__uset_SET_FULL_SCREEN_MODE(this, jr_literal(&jls_20c143be1fd5, "setFullScreenMode"))
    if (jexc != 0) {
        return 0
    }
    CanvasStrings__uset_SIZE_CHANGED(this, jr_literal(&jls_ed879b5c07ef, "sizeChanged"))
    if (jexc != 0) {
        return 0
    }
    CanvasStrings__uset_SCALED_IMAGES(this, jr_literal(&jls_f7b8a953958d, "scaledImages"))
    if (jexc != 0) {
        return 0
    }
    CanvasStrings__uset_PAINT(this, jr_literal(&jls_77e97a4303be, "paint"))
    if (jexc != 0) {
        return 0
    }
    CanvasStrings__uset_ON_DISPLAY_CHANGE_EVENT(this, jr_literal(&jls_9bd1a9148ecb, "onDisplayChangeEvent"))
    if (jexc != 0) {
        return 0
    }
    CanvasStrings__uset_UPDATE_MEASUREMENT(this, jr_literal(&jls_439d9d99e9e7, "updateMeasurement"))
    if (jexc != 0) {
        return 0
    }
    CanvasStrings__uset_FD_WIDTH(this, jr_literal(&jls_275c93f3e3d5, " font/display width: "))
    if (jexc != 0) {
        return 0
    }
    CanvasStrings__uset_FD_HEIGHT(this, jr_literal(&jls_867704b8f2df, " font/display height: "))
    if (jexc != 0) {
        return 0
    }
    CanvasStrings__uset_EMPTY_CHILD_NAME_LIST(this, jm_getImmutableInstance_0(BasicArrayListUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    CanvasStrings__uset_ABOUT(this, jr_literal(&jls_f404529fed4d, "About"))
    if (jexc != 0) {
        return 0
    }
    CanvasStrings__uset_OPTIONS(this, jr_literal(&jls_2f4bbfe0a2fb, "Options"))
    if (jexc != 0) {
        return 0
    }
    CanvasStrings__uset_FONT_ATLAS(this, jr_literal(&jls_11726aaf570a, "/font.png"))
    if (jexc != 0) {
        return 0
    }
    CanvasStrings__uset_OBJ_MODEL(this, jr_literal(&jls_331abb3f7263, "_obj"))
    if (jexc != 0) {
        return 0
    }
    CanvasStrings__uset_MD2_MODEL(this, jr_literal(&jls_782eaaaab36e, "_md2"))
    if (jexc != 0) {
        return 0
    }
    CanvasStrings__uset__PNG(this, jr_literal(&jls_e8163c1c2261, ".png"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func CanvasStrings__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return CanvasStrings__initFields(this)
    return 0
}
func CanvasStrings__new_0() int64 {
    CanvasStrings__clinit()
    var this int64 = jnew(jcid_CanvasStrings, jsize_CanvasStrings)
    _ = this
    CanvasStrings__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CanvasStrings__s_getInstance_0() int64 {
    CanvasStrings__clinit()
        return CanvasStrings__sget_instance()
    return 0
    return 0
}
var jls_a2bd951e0544 int64 = 0
var jls_383e0de52f7e int64 = 0
var jls_7fd09c568d5d int64 = 0
var jls_20c143be1fd5 int64 = 0
var jls_ed879b5c07ef int64 = 0
var jls_f7b8a953958d int64 = 0
var jls_77e97a4303be int64 = 0
var jls_9bd1a9148ecb int64 = 0
var jls_439d9d99e9e7 int64 = 0
var jls_275c93f3e3d5 int64 = 0
var jls_867704b8f2df int64 = 0
var jls_f404529fed4d int64 = 0
var jls_2f4bbfe0a2fb int64 = 0
var jls_11726aaf570a int64 = 0
var jls_331abb3f7263 int64 = 0
var jls_782eaaaab36e int64 = 0
var jls_e8163c1c2261 int64 = 0


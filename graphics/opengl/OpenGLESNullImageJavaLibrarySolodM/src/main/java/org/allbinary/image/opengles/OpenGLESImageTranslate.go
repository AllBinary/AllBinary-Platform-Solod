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
// jpackage org.allbinary.image.opengles

// jclass OpenGLESImageTranslate extends Object
var OpenGLESImageTranslate__sinit int64 = 0
var OpenGLESImageTranslate__sv_instance int64 = 0
func OpenGLESImageTranslate__sget_instance() int64 {
    OpenGLESImageTranslate__clinit()
    return OpenGLESImageTranslate__sv_instance
    return 0
}
func OpenGLESImageTranslate__sset_instance(v int64) int64 {
    OpenGLESImageTranslate__clinit()
    OpenGLESImageTranslate__sv_instance = v
    return v
    return 0
}
func OpenGLESImageTranslate__clinit() int64 {
    if (OpenGLESImageTranslate__sinit != 0) {
        return 0
    }
    OpenGLESImageTranslate__sinit = 1
    Object__clinit()
    OpenGLESImageTranslate__sv_instance = OpenGLESImageTranslate__new_0()
    return 0
    return 0
}
func OpenGLESImageTranslate__initFields(this int64) int64 {
    return 0
    return 0
}
func OpenGLESImageTranslate__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return OpenGLESImageTranslate__initFields(this)
    return 0
}
func OpenGLESImageTranslate__new_0() int64 {
    OpenGLESImageTranslate__clinit()
    var this int64 = jnew(jcid_OpenGLESImageTranslate, jsize_OpenGLESImageTranslate)
    _ = this
    OpenGLESImageTranslate__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func OpenGLESImageTranslate__s_getInstance_0() int64 {
    OpenGLESImageTranslate__clinit()
        return OpenGLESImageTranslate__sget_instance()
    return 0
    return 0
}
func OpenGLESImageTranslate__m_translate_4__pOODD(this int64, p_gl int64, p_openGLESImage int64, p_x int64, p_y int64) int64 {
    var l_gl int64 = p_gl
    _ = l_gl
    var l_openGLESImage int64 = p_openGLESImage
    _ = l_openGLESImage
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        jm_translate_3__hODD__xGL10_float_float(jgetf_imageProcessor(l_openGLESImage), l_gl, l_x, l_y)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func OpenGLESImageTranslate__m_translate2_2__pOO(this int64, p_gl int64, p_openGLESImage int64) int64 {
    var l_gl int64 = p_gl
    _ = l_gl
    var l_openGLESImage int64 = p_openGLESImage
    _ = l_openGLESImage
    return 0
    return 0
}


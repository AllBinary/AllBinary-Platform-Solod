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

// jclass AllBinaryRendererBase3 extends Object
// jfield AllBinaryRendererBase3 list
var AllBinaryRendererBase3__sinit int64 = 0
func AllBinaryRendererBase3__clinit() int64 {
    if (AllBinaryRendererBase3__sinit != 0) {
        return 0
    }
    AllBinaryRendererBase3__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func AllBinaryRendererBase3__initFields(this int64) int64 {
    AllBinaryRendererBase3__uset_list(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func AllBinaryRendererBase3__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return AllBinaryRendererBase3__initFields(this)
    return 0
}
func AllBinaryRendererBase3__new_0() int64 {
    AllBinaryRendererBase3__clinit()
    var this int64 = jnew(jcid_AllBinaryRendererBase3, jsize_AllBinaryRendererBase3)
    _ = this
    AllBinaryRendererBase3__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func AllBinaryRendererBase3__m_update_1__pO(this int64, p_gl int64) int64 {
    var l_gl int64 = p_gl
    _ = l_gl
        for jt(jb(jm_size_0(AllBinaryRendererBase3__uget_list(this)) > 0)) {
            var l_openGLESImage int64 = jm_removeAt_1__hI(AllBinaryRendererBase3__uget_list(this), 0)
            _ = l_openGLESImage
            if (jexc != 0) {
    break
    }
            if jt(jb(l_openGLESImage != 0)) {
                jm_set_1__hO__xGL10(l_openGLESImage, l_gl)
                if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func AllBinaryRendererBase3__m_add_1__pO(this int64, p_image int64) int64 {
    var l_image int64 = p_image
    _ = l_image
        jm_add_1__hO__xImage(AllBinaryRendererBase3__uget_list(this), l_image)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}


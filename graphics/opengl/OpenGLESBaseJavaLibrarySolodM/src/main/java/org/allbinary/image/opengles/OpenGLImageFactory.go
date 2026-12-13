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
// jpackage org.allbinary.image.opengles

// jclass OpenGLImageFactory extends Object
var OpenGLImageFactory__sinit int64 = 0
var OpenGLImageFactory__sv_NULL_OPENGL_IMAGE_FACTORY int64 = 0
func OpenGLImageFactory__sget_NULL_OPENGL_IMAGE_FACTORY() int64 {
    OpenGLImageFactory__clinit()
    return OpenGLImageFactory__sv_NULL_OPENGL_IMAGE_FACTORY
    return 0
}
func OpenGLImageFactory__sset_NULL_OPENGL_IMAGE_FACTORY(v int64) int64 {
    OpenGLImageFactory__clinit()
    OpenGLImageFactory__sv_NULL_OPENGL_IMAGE_FACTORY = v
    return v
    return 0
}
func OpenGLImageFactory__clinit() int64 {
    if (OpenGLImageFactory__sinit != 0) {
        return 0
    }
    OpenGLImageFactory__sinit = 1
    Object__clinit()
    OpenGLImageFactory__sv_NULL_OPENGL_IMAGE_FACTORY = OpenGLImageFactory__new_0()
    return 0
    return 0
}
func OpenGLImageFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func OpenGLImageFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return OpenGLImageFactory__initFields(this)
    return 0
}
func OpenGLImageFactory__new_0() int64 {
    OpenGLImageFactory__clinit()
    var this int64 = jnew(jcid_OpenGLImageFactory, jsize_OpenGLImageFactory)
    _ = this
    OpenGLImageFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func OpenGLImageFactory__m_getInstance_3__pOOO(this int64, p_image int64, p_bitmapFactory int64, p_textureFactory int64) int64 {
    var l_image int64 = p_image
    _ = l_image
    var l_bitmapFactory int64 = p_bitmapFactory
    _ = l_bitmapFactory
    var l_textureFactory int64 = p_textureFactory
    _ = l_textureFactory
        jthrow(RuntimeException__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}


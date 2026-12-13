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

// jclass OpenGLESGL11VBOImageFactory extends OpenGLImageFactory
var OpenGLESGL11VBOImageFactory__sinit int64 = 0
func OpenGLESGL11VBOImageFactory__clinit() int64 {
    if (OpenGLESGL11VBOImageFactory__sinit != 0) {
        return 0
    }
    OpenGLESGL11VBOImageFactory__sinit = 1
    OpenGLImageFactory__clinit()
    return 0
    return 0
}
func OpenGLESGL11VBOImageFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func OpenGLESGL11VBOImageFactory__init_0(this int64) int64 {
    OpenGLImageFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return OpenGLESGL11VBOImageFactory__initFields(this)
    return 0
}
func OpenGLESGL11VBOImageFactory__new_0() int64 {
    OpenGLESGL11VBOImageFactory__clinit()
    var this int64 = jnew(jcid_OpenGLESGL11VBOImageFactory, jsize_OpenGLESGL11VBOImageFactory)
    _ = this
    OpenGLESGL11VBOImageFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func OpenGLESGL11VBOImageFactory__m_getInstance_3__pOOO(this int64, p_image int64, p_bitmapFactory int64, p_textureFactory int64) int64 {
    var l_image int64 = p_image
    _ = l_image
    var l_bitmapFactory int64 = p_bitmapFactory
    _ = l_bitmapFactory
    var l_textureFactory int64 = p_textureFactory
    _ = l_textureFactory
        return OpenGLESGL10Image__new_3(l_image, l_bitmapFactory, l_textureFactory)
    return 0
    return 0
}


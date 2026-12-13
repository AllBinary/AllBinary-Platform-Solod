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

// jclass OpenGLESImage extends Image implements OpenGLSurfaceChangedInterface
// jfield OpenGLESImage commonStrings textureFactory openGLBitmap openGLESImageProperties imageProcessor openGLESImageTranslate
var OpenGLESImage__sinit int64 = 0
var OpenGLESImage__sv_NULL_OPENGL_IMAGE int64 = 0
func OpenGLESImage__sget_NULL_OPENGL_IMAGE() int64 {
    OpenGLESImage__clinit()
    return OpenGLESImage__sv_NULL_OPENGL_IMAGE
    return 0
}
func OpenGLESImage__sset_NULL_OPENGL_IMAGE(v int64) int64 {
    OpenGLESImage__clinit()
    OpenGLESImage__sv_NULL_OPENGL_IMAGE = v
    return v
    return 0
}
var OpenGLESImage__sv_texture2dList int64 = 0
func OpenGLESImage__sget_texture2dList() int64 {
    OpenGLESImage__clinit()
    return OpenGLESImage__sv_texture2dList
    return 0
}
func OpenGLESImage__sset_texture2dList(v int64) int64 {
    OpenGLESImage__clinit()
    OpenGLESImage__sv_texture2dList = v
    return v
    return 0
}
var OpenGLESImage__sv_TYPE int64 = 0
func OpenGLESImage__sget_TYPE() int64 {
    OpenGLESImage__clinit()
    return OpenGLESImage__sv_TYPE
    return 0
}
func OpenGLESImage__sset_TYPE(v int64) int64 {
    OpenGLESImage__clinit()
    OpenGLESImage__sv_TYPE = v
    return v
    return 0
}
func OpenGLESImage__clinit() int64 {
    if (OpenGLESImage__sinit != 0) {
        return 0
    }
    OpenGLESImage__sinit = 1
    Image__clinit()
    OpenGLESImage__sv_NULL_OPENGL_IMAGE = OpenGLESImage__new_3(NullImage__sget_NULL_IMAGE(), PlatformBitmapBaseFactory__sget_NULL_PLATFORM_BITMAP_BASE_FACTORY(), PlatformTextureBaseFactory__sget_NULL_PLATFORM_TEXTURE_BASE_FACTORY())
    OpenGLESImage__sv_texture2dList = BasicArrayListD__new_0()
    OpenGLESImage__sv_TYPE = 4
    return 0
    return 0
}
func OpenGLESImage__initFields(this int64) int64 {
    OpenGLESImage__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    OpenGLESImage__uset_openGLESImageProperties(this, OpenGLESImageProperties__new_0())
    if (jexc != 0) {
        return 0
    }
    OpenGLESImage__uset_imageProcessor(this, OpenGLESImageProcessor__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    OpenGLESImage__uset_openGLESImageTranslate(this, OpenGLESImageTranslate__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func OpenGLESImage__init_3(this int64, p_image int64, p_bitmapFactory int64, p_textureFactory int64) int64 {
    var l_image int64 = p_image
    _ = l_image
    var l_bitmapFactory int64 = p_bitmapFactory
    _ = l_bitmapFactory
    var l_textureFactory int64 = p_textureFactory
    _ = l_textureFactory
    Image__init_0(this)
    if (jexc != 0) {
        return 0
    }
    OpenGLESImage__initFields(this)
        OpenGLESImage__uset_openGLBitmap(this, jm_createBitmap_1__hO__xImage(l_bitmapFactory, l_image))
        if (jexc != 0) {
    return 0
    }
        OpenGLESImage__uset_textureFactory(this, l_textureFactory)
    return 0
    return 0
}
func OpenGLESImage__new_3(p_image int64, p_bitmapFactory int64, p_textureFactory int64) int64 {
    OpenGLESImage__clinit()
    var this int64 = jnew(jcid_OpenGLESImage, jsize_OpenGLESImage)
    _ = this
    OpenGLESImage__init_3(this, p_image, p_bitmapFactory, p_textureFactory)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func OpenGLESImage__m_set_1__pO(this int64, p_gl int64) int64 {
    var l_gl int64 = p_gl
    _ = l_gl
        jthrow(Exception__new_1(jgetf_NOT_IMPLEMENTED(OpenGLESImage__uget_commonStrings(this))))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func OpenGLESImage__m_initTexture_1__pO(this int64, p_gl int64) int64 {
    var l_gl int64 = p_gl
    _ = l_gl
        return 0
    return 0
    return 0
}
func OpenGLESImage__m_drawRegion_9__pOIDDDDIII(this int64, p_gl int64, p_viewHeight int64, p_x_src int64, p_y_src int64, p_width int64, p_height int64, p_x int64, p_y int64, p_z int64) int64 {
    var l_gl int64 = p_gl
    _ = l_gl
    var l_viewHeight int64 = p_viewHeight
    _ = l_viewHeight
    var l_x_src int64 = p_x_src
    _ = l_x_src
    var l_y_src int64 = p_y_src
    _ = l_y_src
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
    var l_z int64 = p_z
    _ = l_z
    return 0
    return 0
}
func OpenGLESImage__m_draw_4__pOIII(this int64, p_gl int64, p_x int64, p_y int64, p_z int64) int64 {
    var l_gl int64 = p_gl
    _ = l_gl
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
    var l_z int64 = p_z
    _ = l_z
    return 0
    return 0
}
func OpenGLESImage__m_getType_0(this int64) int64 {
        return OpenGLESImage__sget_TYPE()
    return 0
    return 0
}


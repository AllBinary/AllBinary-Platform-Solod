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
// jpackage org.allbinary.graphics.opengles

// jclass OpenGLCapabilities extends Object
// jfield OpenGLCapabilities CUSTOM_GL_SURFACE_VIEW VERSION_1_0 VERSION_1_1 VERSION_2_0 VERSION_3_0 VERSION_3_1 VERSION_3_2 VERSION_HIGHER_THAN_EXISTS glVersion shaderVersion glInstanceVersion maxTextureSize
var OpenGLCapabilities__sinit int64 = 0
var OpenGLCapabilities__sv_instance int64 = 0
func OpenGLCapabilities__sget_instance() int64 {
    OpenGLCapabilities__clinit()
    return OpenGLCapabilities__sv_instance
    return 0
}
func OpenGLCapabilities__sset_instance(v int64) int64 {
    OpenGLCapabilities__clinit()
    OpenGLCapabilities__sv_instance = v
    return v
    return 0
}
func OpenGLCapabilities__clinit() int64 {
    if (OpenGLCapabilities__sinit != 0) {
        return 0
    }
    OpenGLCapabilities__sinit = 1
    Object__clinit()
    OpenGLCapabilities__sv_instance = OpenGLCapabilities__new_0()
    return 0
    return 0
}
func OpenGLCapabilities__initFields(this int64) int64 {
    OpenGLCapabilities__uset_CUSTOM_GL_SURFACE_VIEW(this, 1)
    if (jexc != 0) {
        return 0
    }
    OpenGLCapabilities__uset_VERSION_1_0(this, jr_literal(&jls_ee383407c93a, "1.0"))
    if (jexc != 0) {
        return 0
    }
    OpenGLCapabilities__uset_VERSION_1_1(this, jr_literal(&jls_ba61d0ee556d, "1.1"))
    if (jexc != 0) {
        return 0
    }
    OpenGLCapabilities__uset_VERSION_2_0(this, jr_literal(&jls_ea11b4945945, "2.0"))
    if (jexc != 0) {
        return 0
    }
    OpenGLCapabilities__uset_VERSION_3_0(this, jr_literal(&jls_a629005e3c81, "3.0"))
    if (jexc != 0) {
        return 0
    }
    OpenGLCapabilities__uset_VERSION_3_1(this, jr_literal(&jls_e1bfbfbcd014, "3.1"))
    if (jexc != 0) {
        return 0
    }
    OpenGLCapabilities__uset_VERSION_3_2(this, jr_literal(&jls_8f55e1669286, "3.2"))
    if (jexc != 0) {
        return 0
    }
    OpenGLCapabilities__uset_VERSION_HIGHER_THAN_EXISTS(this, jr_literal(&jls_2cf5c5cec5c3, "999.999"))
    if (jexc != 0) {
        return 0
    }
    OpenGLCapabilities__uset_glVersion(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    OpenGLCapabilities__uset_shaderVersion(this, 0)
    if (jexc != 0) {
        return 0
    }
    OpenGLCapabilities__uset_glInstanceVersion(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    OpenGLCapabilities__uset_maxTextureSize(this, 64)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func OpenGLCapabilities__s_getInstance_0() int64 {
    OpenGLCapabilities__clinit()
        return OpenGLCapabilities__sget_instance()
    return 0
    return 0
}
func OpenGLCapabilities__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    OpenGLCapabilities__initFields(this)
    return 0
    return 0
}
func OpenGLCapabilities__new_0() int64 {
    OpenGLCapabilities__clinit()
    var this int64 = jnew(jcid_OpenGLCapabilities, jsize_OpenGLCapabilities)
    _ = this
    OpenGLCapabilities__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func OpenGLCapabilities__m_isInitialized_0(this int64) int64 {
        return 1
    return 0
    return 0
}
func OpenGLCapabilities__m_initCapabilities_1__pO(this int64, p_gl int64) int64 {
    var l_gl int64 = p_gl
    _ = l_gl
    return 0
    return 0
}
func OpenGLCapabilities__m_isGlExtensionDrawTexture_0(this int64) int64 {
        return 0
    return 0
    return 0
}
func OpenGLCapabilities__m_getGlVersion_0(this int64) int64 {
        return OpenGLCapabilities__uget_glVersion(this)
    return 0
    return 0
}
func OpenGLCapabilities__m_isVertexBufferObjectSupport_0(this int64) int64 {
        return 0
    return 0
    return 0
}
func OpenGLCapabilities__m_isTextureSizeValid_1__pI(this int64, p_widthAndHeight int64) int64 {
    var l_widthAndHeight int64 = p_widthAndHeight
    _ = l_widthAndHeight
        return 1
    return 0
    return 0
}
var jls_ee383407c93a int64 = 0
var jls_ba61d0ee556d int64 = 0
var jls_ea11b4945945 int64 = 0
var jls_a629005e3c81 int64 = 0
var jls_e1bfbfbcd014 int64 = 0
var jls_8f55e1669286 int64 = 0
var jls_2cf5c5cec5c3 int64 = 0


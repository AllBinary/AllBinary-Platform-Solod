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
// jfield OpenGLCapabilities logUtil CUSTOM_GL_SURFACE_VIEW stringUtil initialized glVersionString glShaderVersionString shaderVersion glRenderer glVendor glExtensions possiblyAccelerated acceleratedString maxTextureSize VERSION_1_0 VERSION_1_1 VERSION_2_0 VERSION_3_0 VERSION_3_1 VERSION_3_2 VERSION_HIGHER_THAN_EXISTS VERSION_UNK GL_EXT_GPU_SHADER_100 GL_EXT_GPU_SHADER4 glVersion glInstanceVersion glExtensionDrawTexture glThreedDrawTexture glExtensionGPUShader4 glExtensionGPUShader100 vertexBufferObjectSupport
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
    OpenGLCapabilities__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    OpenGLCapabilities__uset_CUSTOM_GL_SURFACE_VIEW(this, 1)
    if (jexc != 0) {
        return 0
    }
    OpenGLCapabilities__uset_stringUtil(this, StringUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    OpenGLCapabilities__uset_initialized(this, 0)
    if (jexc != 0) {
        return 0
    }
    OpenGLCapabilities__uset_glVersionString(this, jgetf_EMPTY_STRING(OpenGLCapabilities__uget_stringUtil(this)))
    if (jexc != 0) {
        return 0
    }
    OpenGLCapabilities__uset_glShaderVersionString(this, jgetf_EMPTY_STRING(OpenGLCapabilities__uget_stringUtil(this)))
    if (jexc != 0) {
        return 0
    }
    OpenGLCapabilities__uset_shaderVersion(this, 0)
    if (jexc != 0) {
        return 0
    }
    OpenGLCapabilities__uset_glRenderer(this, jgetf_EMPTY_STRING(OpenGLCapabilities__uget_stringUtil(this)))
    if (jexc != 0) {
        return 0
    }
    OpenGLCapabilities__uset_glVendor(this, jgetf_EMPTY_STRING(OpenGLCapabilities__uget_stringUtil(this)))
    if (jexc != 0) {
        return 0
    }
    OpenGLCapabilities__uset_glExtensions(this, jgetf_EMPTY_STRING(OpenGLCapabilities__uget_stringUtil(this)))
    if (jexc != 0) {
        return 0
    }
    OpenGLCapabilities__uset_acceleratedString(this, jgetf_EMPTY_STRING(OpenGLCapabilities__uget_stringUtil(this)))
    if (jexc != 0) {
        return 0
    }
    OpenGLCapabilities__uset_maxTextureSize(this, 64)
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
    OpenGLCapabilities__uset_VERSION_UNK(this, jr_literal(&jls_a8f938b55087, "Unk"))
    if (jexc != 0) {
        return 0
    }
    OpenGLCapabilities__uset_GL_EXT_GPU_SHADER_100(this, jr_literal(&jls_b146df0804e5, "GL_ARB_shading_language_100"))
    if (jexc != 0) {
        return 0
    }
    OpenGLCapabilities__uset_GL_EXT_GPU_SHADER4(this, jr_literal(&jls_5dbcfffaea03, "GL_EXT_gpu_shader4"))
    if (jexc != 0) {
        return 0
    }
    OpenGLCapabilities__uset_glVersion(this, OpenGLCapabilities__uget_glVersionString(this))
    if (jexc != 0) {
        return 0
    }
    OpenGLCapabilities__uset_glInstanceVersion(this, OpenGLCapabilities__uget_VERSION_UNK(this))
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
        return OpenGLCapabilities__uget_initialized(this)
    return 0
    return 0
}
func OpenGLCapabilities__m_requireInitialization_0(this int64) int64 {
    return 0
    return 0
}
func OpenGLCapabilities__m_initCapabilities_1__pO(this int64, p_gl int64) int64 {
    var l_gl int64 = p_gl
    _ = l_gl
        var l_METHOD_NAME int64 = jr_literal(&jls_bf0a041aba20, "initGLCapabilities")
        _ = l_METHOD_NAME
        for {
            var l_features int64 = Features__s_getInstance_0()
            _ = l_features
            if (jexc != 0) {
    break
    }
            var l_openGLFeatureFactory int64 = OpenGLFeatureFactory__s_getInstance_0()
            _ = l_openGLFeatureFactory
            if (jexc != 0) {
    break
    }
            var l_openGLImageSpecificFactory int64 = OpenGLImageSpecificFactory__s_getInstance_0()
            _ = l_openGLImageSpecificFactory
            if (jexc != 0) {
    break
    }
            var l_stringBuffer int64 = StringMaker__new_0()
            _ = l_stringBuffer
            if (jexc != 0) {
    break
    }
            OpenGLCapabilities__uset_glVersionString(this, jm_glGetString_1__hI(l_gl, GL10__sget_GL_VERSION()))
            if (jexc != 0) {
    break
    }
            var l_GL_SHADING_LANGUAGE_VERSION int64 = 35724
            _ = l_GL_SHADING_LANGUAGE_VERSION
            OpenGLCapabilities__uset_glShaderVersionString(this, jm_glGetString_1__hI(l_gl, l_GL_SHADING_LANGUAGE_VERSION))
            if (jexc != 0) {
    break
    }
            if jt(jb(OpenGLCapabilities__uget_glShaderVersionString(this) == 0)) {
                OpenGLCapabilities__uset_glShaderVersionString(this, jgetf_EMPTY_STRING(OpenGLCapabilities__uget_stringUtil(this)))
            }
            for {
                if jt(jb(jt(jb(OpenGLCapabilities__uget_glShaderVersionString(this) != 0)) && jt(jb(String__m_indexOfChar_1(OpenGLCapabilities__uget_glShaderVersionString(this), 46) >= 0)))) {
                    var l_startIndex int64 = String__m_lastIndexOfChar_1(OpenGLCapabilities__uget_glShaderVersionString(this), 32)
                    _ = l_startIndex
                    if (jexc != 0) {
    break
    }
                    if jt(jb(l_startIndex >= 0)) {
                        OpenGLCapabilities__uset_glShaderVersionString(this, jm_substring_1__hI(OpenGLCapabilities__uget_glShaderVersionString(this), ji(l_startIndex + 1)))
                        if (jexc != 0) {
    break
    }
                    }
                    OpenGLCapabilities__uset_shaderVersion(this, Integer__s_parseInt_1__hS(jm_replace_2__hSS(OpenGLCapabilities__uget_glShaderVersionString(this), jgetf_PERIOD(CommonSeps__s_getInstance_0()), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))))
                    if (jexc != 0) {
    break
    }
                }
                break
            }
            if (jexc != 0 && (jr_catch(jcid_Exception))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                var l_commonStrings int64 = CommonStrings__s_getInstance_0()
                _ = l_commonStrings
                if (jexc != 0) {
    break
    }
                jm_put_4__hSOSU(OpenGLCapabilities__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, l_METHOD_NAME, l_e)
                if (jexc != 0) {
    break
    }
            }
            if (jexc != 0) {
    break
    }
            OpenGLCapabilities__uset_glRenderer(this, jm_glGetString_1__hI(l_gl, GL10__sget_GL_RENDERER()))
            if (jexc != 0) {
    break
    }
            OpenGLCapabilities__uset_glVendor(this, jm_glGetString_1__hI(l_gl, GL10__sget_GL_VENDOR()))
            if (jexc != 0) {
    break
    }
            OpenGLCapabilities__uset_glExtensions(this, jm_glGetString_1__hI(l_gl, GL10__sget_GL_EXTENSIONS()))
            if (jexc != 0) {
    break
    }
            if jt(jb(jm_indexOf_1__hS(OpenGLCapabilities__uget_glExtensions(this), OpenGLCapabilities__uget_GL_EXT_GPU_SHADER_100(this)) >= 0)) {
                OpenGLCapabilities__uset_glExtensionGPUShader100(this, 1)
            } else {
                OpenGLCapabilities__uset_glExtensionGPUShader100(this, 0)
            }
            if jt(jb(jm_indexOf_1__hS(OpenGLCapabilities__uget_glExtensions(this), OpenGLCapabilities__uget_GL_EXT_GPU_SHADER4(this)) >= 0)) {
                OpenGLCapabilities__uset_glExtensionGPUShader4(this, 1)
            } else {
                OpenGLCapabilities__uset_glExtensionGPUShader4(this, 0)
            }
            if jt(jb(OpenGLCapabilities__uget_glRenderer(this) == 0)) {
                OpenGLCapabilities__uset_glRenderer(this, jgetf_EMPTY_STRING(OpenGLCapabilities__uget_stringUtil(this)))
            }
            if jt(jb(jm_indexOf_1__hS(jm_toLowerCase_0(OpenGLCapabilities__uget_glRenderer(this)), jr_literal(&jls_2330db52ea54, "pixelflinger")) >= 0)) {
                OpenGLCapabilities__uset_acceleratedString(this, jr_concat(jr_literal(&jls_ea59e1497f49, "Probably Not for "), OpenGLCapabilities__uget_glRenderer(this)))
                OpenGLCapabilities__uset_possiblyAccelerated(this, 0)
            } else {
                OpenGLCapabilities__uset_acceleratedString(this, jr_concat(jr_literal(&jls_3732a4da73ee, "Probably for "), OpenGLCapabilities__uget_glRenderer(this)))
                OpenGLCapabilities__uset_possiblyAccelerated(this, 1)
            }
            OpenGLCapabilities__uset_glExtensionDrawTexture(this, 0)
            if jt(jb(OpenGLCapabilities__uget_glVersionString(this) == 0)) {
                OpenGLCapabilities__uset_glVersionString(this, jgetf_EMPTY_STRING(OpenGLCapabilities__uget_stringUtil(this)))
                OpenGLCapabilities__uset_glVersion(this, OpenGLCapabilities__uget_VERSION_UNK(this))
            } else if jt(jb(jm_indexOf_1__hS(OpenGLCapabilities__uget_glVersionString(this), jr_literal(&jls_63685dc62818, " 1.0")) >= 0)) {
                OpenGLCapabilities__uset_glVersion(this, OpenGLCapabilities__uget_VERSION_1_0(this))
            } else if jt(jb(jm_indexOf_1__hS(OpenGLCapabilities__uget_glVersionString(this), jr_literal(&jls_58d0dad6d77b, " 1.1")) >= 0)) {
                OpenGLCapabilities__uset_glVersion(this, OpenGLCapabilities__uget_VERSION_1_1(this))
            } else {
                OpenGLCapabilities__uset_glVersion(this, OpenGLCapabilities__uget_VERSION_UNK(this))
            }
            if jt(jb(jisa(jclass(l_gl), jcid_GL11))) {
                OpenGLCapabilities__uset_glInstanceVersion(this, OpenGLCapabilities__uget_VERSION_1_1(this))
            } else if jt(jb(jisa(jclass(l_gl), jcid_GL10))) {
                OpenGLCapabilities__uset_glInstanceVersion(this, OpenGLCapabilities__uget_VERSION_1_0(this))
            }
            if jt(jb(OpenGLCapabilities__uget_glVendor(this) == 0)) {
                OpenGLCapabilities__uset_glVendor(this, jgetf_EMPTY_STRING(OpenGLCapabilities__uget_stringUtil(this)))
            }
            if jt(jb(OpenGLCapabilities__uget_glExtensions(this) == 0)) {
                OpenGLCapabilities__uset_glExtensions(this, jgetf_EMPTY_STRING(OpenGLCapabilities__uget_stringUtil(this)))
            }
            if jt(OpenGLCapabilities__uget_possiblyAccelerated(this)) {
                PreLogUtil__s_put_3__hSOS(jm_toString_0(jm_appendboolean_1__hZ(jm_append_1__hS(jm_appendboolean_1__hZ(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_0c52f741e897, "VBO:?")), (jb(OpenGLCapabilities__uget_glInstanceVersion(this) == OpenGLCapabilities__uget_VERSION_1_1(this)))), jr_literal(&jls_aa89c679273c, "||")), jm_isExtension_1__hU(this, jgetf_OPENGL_VERTEX_BUFFER_OBJECT(l_openGLFeatureFactory)))), this, l_METHOD_NAME)
                if (jexc != 0) {
    break
    }
                if jt((jb(jt(jb(OpenGLCapabilities__uget_glInstanceVersion(this) == OpenGLCapabilities__uget_VERSION_1_1(this))) || jt(jm_isExtension_1__hU(this, jgetf_OPENGL_VERTEX_BUFFER_OBJECT(l_openGLFeatureFactory)))))) {
                    if jt(AndroidUtil__s_isAndroid_0()) {
                        PreLogUtil__s_put_3__hSOS(jr_literal(&jls_1299c46556ef, "VBO implementation was detected, but disabled by default for Android"), this, l_METHOD_NAME)
                        if (jexc != 0) {
    break
    }
                    } else {
                        PreLogUtil__s_put_3__hSOS(jr_literal(&jls_05ffb021e297, "VBO implementation was detected, but disabled for now"), this, l_METHOD_NAME)
                        if (jexc != 0) {
    break
    }
                    }
                }
            }
            var l_stringUtil int64 = StringUtil__s_getInstance_0()
            _ = l_stringUtil
            if (jexc != 0) {
    break
    }
            if jt(jm_isDefault_1__hU(l_features, jgetf_OPENGL_AUTO_SELECT(l_openGLFeatureFactory))) {
                if jt(OpenGLCapabilities__uget_vertexBufferObjectSupport(this)) {
                    jm_setImageFactory_1__hO__xOpenGLESGL11VBOImageFactory(l_openGLImageSpecificFactory, OpenGLESGL11VBOImageFactory__new_0())
                    if (jexc != 0) {
    break
    }
                } else {
                    jm_append_1__hS(l_stringBuffer, jr_literal(&jls_4300bd8259be, "OpenGL is on but "))
                    if (jexc != 0) {
    break
    }
                    jm_append_1__hS(l_stringBuffer, jm_toString_1__hU(l_stringUtil, jgetf_OPENGL_DRAW_TEXTURE(l_openGLFeatureFactory)))
                    if (jexc != 0) {
    break
    }
                    jm_append_1__hS(l_stringBuffer, jr_literal(&jls_1210ae46615a, " was not available"))
                    if (jexc != 0) {
    break
    }
                    PreLogUtil__s_put_3__hSOS(jm_toString_0(l_stringBuffer), this, l_METHOD_NAME)
                    if (jexc != 0) {
    break
    }
                    jm_setImageFactory_1__hO__xOpenGLESGL10ImageFactory(l_openGLImageSpecificFactory, OpenGLESGL10ImageFactory__new_0())
                    if (jexc != 0) {
    break
    }
                }
            } else {
                jm_append_1__hS(l_stringBuffer, jm_toString_1__hU(l_stringUtil, jgetf_OPENGL_AUTO_SELECT(l_openGLFeatureFactory)))
                if (jexc != 0) {
    break
    }
                jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c1a2980a5345, " is not on"))
                if (jexc != 0) {
    break
    }
                PreLogUtil__s_put_3__hSOS(jm_toString_0(l_stringBuffer), this, l_METHOD_NAME)
                if (jexc != 0) {
    break
    }
                jm_setImageFactory_1__hO__xOpenGLESGL10ImageFactory(l_openGLImageSpecificFactory, OpenGLESGL10ImageFactory__new_0())
                if (jexc != 0) {
    break
    }
            }
            var l_maxTextureSizeArray int64 = jr_newArray(1)
            _ = l_maxTextureSizeArray
            if (jexc != 0) {
    break
    }
            jm_glGetIntegerv_3__hIAI(l_gl, GL10__sget_GL_MAX_TEXTURE_SIZE(), l_maxTextureSizeArray, 0)
            if (jexc != 0) {
    break
    }
            OpenGLCapabilities__uset_maxTextureSize(this, jr_aget(l_maxTextureSizeArray, 0))
            if (jexc != 0) {
    break
    }
            OpenGLCapabilities__uset_initialized(this, 1)
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            var l_commonStrings int64 = CommonStrings__s_getInstance_0()
            _ = l_commonStrings
            if (jexc != 0) {
    return 0
    }
            jm_put_4__hSOSU(OpenGLCapabilities__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, l_METHOD_NAME, l_e)
            if (jexc != 0) {
    return 0
    }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func OpenGLCapabilities__m_isExtension_1__pO(this int64, p_gameFeature int64) int64 {
    var l_gameFeature int64 = p_gameFeature
    _ = l_gameFeature
        var l_index int64 = jm_indexOf_1__hS(OpenGLCapabilities__uget_glExtensions(this), jm_getName_0(l_gameFeature))
        _ = l_index
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_index >= 0)) {
            return 1
        } else {
            return 0
        }
    return 0
    return 0
}
func OpenGLCapabilities__m_isGlExtensionDrawTexture_0(this int64) int64 {
        jm_requireInitialization_0(this)
        if (jexc != 0) {
    return 0
    }
        return OpenGLCapabilities__uget_glExtensionDrawTexture(this)
    return 0
    return 0
}
func OpenGLCapabilities__m_isGlExtensionGPUShader100_0(this int64) int64 {
        return OpenGLCapabilities__uget_glExtensionGPUShader100(this)
    return 0
    return 0
}
func OpenGLCapabilities__m_isGlExtensionGPUShader4_0(this int64) int64 {
        jm_requireInitialization_0(this)
        if (jexc != 0) {
    return 0
    }
        return OpenGLCapabilities__uget_glExtensionGPUShader4(this)
    return 0
    return 0
}
func OpenGLCapabilities__m_getGlVersion_0(this int64) int64 {
        jm_requireInitialization_0(this)
        if (jexc != 0) {
    return 0
    }
        return OpenGLCapabilities__uget_glVersion(this)
    return 0
    return 0
}
func OpenGLCapabilities__m_getGlVersionString_0(this int64) int64 {
        jm_requireInitialization_0(this)
        if (jexc != 0) {
    return 0
    }
        return OpenGLCapabilities__uget_glVersionString(this)
    return 0
    return 0
}
func OpenGLCapabilities__m_getGlShaderVersion_0(this int64) int64 {
        jm_requireInitialization_0(this)
        if (jexc != 0) {
    return 0
    }
        return OpenGLCapabilities__uget_glShaderVersionString(this)
    return 0
    return 0
}
func OpenGLCapabilities__m_isGlThreedDrawTexture_0(this int64) int64 {
        jm_requireInitialization_0(this)
        if (jexc != 0) {
    return 0
    }
        return OpenGLCapabilities__uget_glThreedDrawTexture(this)
    return 0
    return 0
}
func OpenGLCapabilities__m_getGlRenderer_0(this int64) int64 {
        jm_requireInitialization_0(this)
        if (jexc != 0) {
    return 0
    }
        return OpenGLCapabilities__uget_glRenderer(this)
    return 0
    return 0
}
func OpenGLCapabilities__m_isVertexBufferObjectSupport_0(this int64) int64 {
        jm_requireInitialization_0(this)
        if (jexc != 0) {
    return 0
    }
        return OpenGLCapabilities__uget_vertexBufferObjectSupport(this)
    return 0
    return 0
}
func OpenGLCapabilities__m_isTextureSizeValid_1__pI(this int64, p_widthAndHeight int64) int64 {
    var l_widthAndHeight int64 = p_widthAndHeight
    _ = l_widthAndHeight
        jm_requireInitialization_0(this)
        if (jexc != 0) {
    return 0
    }
        if jt(jb(OpenGLCapabilities__uget_maxTextureSize(this) >= l_widthAndHeight)) {
            return 1
        }
        return 0
    return 0
    return 0
}
func OpenGLCapabilities__m_toString_0(this int64) int64 {
        var l_commonSeps int64 = CommonSeps__s_getInstance_0()
        _ = l_commonSeps
        if (jexc != 0) {
    return 0
    }
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_deff58dc112e, "GL_VERSION: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, OpenGLCapabilities__uget_glVersionString(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_1a9304ce6732, " GL_SHADING_LANGUAGE_VERSION: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, OpenGLCapabilities__uget_glShaderVersionString(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_010b3b0b809f, " GL_RENDERER: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, OpenGLCapabilities__uget_glRenderer(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_d4ba1515d3b1, " GL_VENDOR: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, OpenGLCapabilities__uget_glVendor(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(l_commonSeps))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_7b2b51f7b448, " Is Accelerated: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, OpenGLCapabilities__uget_acceleratedString(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(l_commonSeps))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_39e0496f889a, " VBO Support: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendboolean_1__hZ(l_stringBuffer, jm_isVertexBufferObjectSupport_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(l_commonSeps))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_941c8f5b9d43, " Max Texture Size: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, OpenGLCapabilities__uget_maxTextureSize(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(l_commonSeps))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_529eb3512831, " GL_EXTENSIONS: "))
        if (jexc != 0) {
    return 0
    }
        for {
            var l_tokenizer int64 = Tokenizer__new_1(jgetf_SPACE(l_commonSeps))
            _ = l_tokenizer
            if (jexc != 0) {
    break
    }
            var l_list int64 = jm_getTokensFromString_2__hSO__xString_BasicArrayListD(l_tokenizer, OpenGLCapabilities__uget_glExtensions(this), BasicArrayListD__new_0())
            _ = l_list
            if (jexc != 0) {
    break
    }
            var l_size int64 = jm_size_0(l_list)
            _ = l_size
            if (jexc != 0) {
    break
    }
            {
                var l_index int64 = 0
            _ = l_index
                var jfirst_N79144 bool = true
_ = jfirst_N79144
                for {
                    if (!jfirst_N79144) {
                        l_index = ji(l_index + 1)
                    }
                    jfirst_N79144 = false
                    if (!jt(jb(l_index < l_size))) {
                        break
                    }
                jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(l_commonSeps))
                if (jexc != 0) {
    break
    }
                jm_append_1__hS(l_stringBuffer, jm_toString_1__hU(OpenGLCapabilities__uget_stringUtil(this), jr_aget(jgetf_objectArray(l_list), l_index)))
                if (jexc != 0) {
    break
    }
                }
            }
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            var l_commonStrings int64 = CommonStrings__s_getInstance_0()
            _ = l_commonStrings
            if (jexc != 0) {
    return 0
    }
            PreLogUtil__s_putOE_4__hSOSU(jgetf_EXCEPTION(l_commonStrings), this, jgetf_TOSTRING(l_commonStrings), l_e)
            if (jexc != 0) {
    return 0
    }
        }
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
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
var jls_a8f938b55087 int64 = 0
var jls_b146df0804e5 int64 = 0
var jls_5dbcfffaea03 int64 = 0
var jls_bf0a041aba20 int64 = 0
var jls_2330db52ea54 int64 = 0
var jls_ea59e1497f49 int64 = 0
var jls_3732a4da73ee int64 = 0
var jls_63685dc62818 int64 = 0
var jls_58d0dad6d77b int64 = 0
var jls_0c52f741e897 int64 = 0
var jls_aa89c679273c int64 = 0
var jls_1299c46556ef int64 = 0
var jls_05ffb021e297 int64 = 0
var jls_4300bd8259be int64 = 0
var jls_1210ae46615a int64 = 0
var jls_c1a2980a5345 int64 = 0
var jls_deff58dc112e int64 = 0
var jls_1a9304ce6732 int64 = 0
var jls_010b3b0b809f int64 = 0
var jls_d4ba1515d3b1 int64 = 0
var jls_7b2b51f7b448 int64 = 0
var jls_39e0496f889a int64 = 0
var jls_941c8f5b9d43 int64 = 0
var jls_529eb3512831 int64 = 0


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

// jclass OpenGLImageCache extends ImageCache
// jfield OpenGLImageCache imageCache preResourceImageUtil gl lock list renderer
var OpenGLImageCache__sinit int64 = 0
func OpenGLImageCache__clinit() int64 {
    if (OpenGLImageCache__sinit != 0) {
        return 0
    }
    OpenGLImageCache__sinit = 1
    ImageCache__clinit()
    return 0
    return 0
}
func OpenGLImageCache__initFields(this int64) int64 {
    OpenGLImageCache__uset_imageCache(this, ImageCacheFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    OpenGLImageCache__uset_preResourceImageUtil(this, PreResourceImageUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    OpenGLImageCache__uset_gl(this, NullGL10__sget_NULL_GL10())
    if (jexc != 0) {
        return 0
    }
    OpenGLImageCache__uset_lock(this, SynchObject__new_0())
    if (jexc != 0) {
        return 0
    }
    OpenGLImageCache__uset_list(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    OpenGLImageCache__uset_renderer(this, AllBinaryRendererBase3__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func OpenGLImageCache__init_0(this int64) int64 {
    ImageCache__init_0(this)
    if (jexc != 0) {
        return 0
    }
    OpenGLImageCache__initFields(this)
    return 0
    return 0
}
func OpenGLImageCache__new_0() int64 {
    OpenGLImageCache__clinit()
    var this int64 = jnew(jcid_OpenGLImageCache, jsize_OpenGLImageCache)
    _ = this
    OpenGLImageCache__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func OpenGLImageCache__m_addListener_1__pO(this int64, p_renderer int64) int64 {
    var l_renderer int64 = p_renderer
    _ = l_renderer
        OpenGLImageCache__uset_renderer(this, l_renderer)
    return 0
    return 0
}
func OpenGLImageCache__m_update_1__pO(this int64, p_gl int64) int64 {
    var l_gl int64 = p_gl
    _ = l_gl
        OpenGLImageCache__uset_gl(this, l_gl)
        {
            {
                var l_index int64 = ji(jm_size_0(OpenGLImageCache__uget_list(this)) - 1)
            _ = l_index
                var jfirst_N77576 bool = true
_ = jfirst_N77576
                for {
                    if (!jfirst_N77576) {
                        l_index = ji(l_index - 1)
                    }
                    jfirst_N77576 = false
                    if (!jt(jb(l_index >= 0))) {
                        break
                    }
                var l_openGLESImage int64 = (jr_aget(jgetf_objectArray(OpenGLImageCache__uget_list(this)), l_index))
                _ = l_openGLESImage
                if (jexc != 0) {
    break
    }
                if jt(jb(l_openGLESImage != OpenGLESImage__sget_NULL_OPENGL_IMAGE())) {
                    jm_set_1__hO__xGL10(l_openGLESImage, l_gl)
                    if (jexc != 0) {
    break
    }
                }
                }
            }
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func OpenGLImageCache__m_createImage_3__pSII(this int64, p_caller int64, p_width int64, p_height int64) int64 {
    var l_caller int64 = p_caller
    _ = l_caller
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
        var l_textureSize int64 = l_width
        _ = l_textureSize
        if jt(jb(l_height > l_width)) {
            l_textureSize = l_height
        }
        for jt(jb((jirem(l_textureSize, 4)) != 0)) {
            l_textureSize = ji(l_textureSize + 1)
        }
        l_width = l_textureSize
        l_height = l_textureSize
        var l_image2 int64 = jm_get_3__hSII(OpenGLImageCache__uget_imageCache(this), l_caller, l_width, l_height)
        _ = l_image2
        if (jexc != 0) {
    return 0
    }
        var l_image int64 = jm_encapsulate_1__hO__xImage(OpenGLImageCache__uget_preResourceImageUtil(this), l_image2)
        _ = l_image
        if (jexc != 0) {
    return 0
    }
        {
            if jt(jb(l_image != NullImage__sget_NULL_IMAGE())) {
                jm_add_1__hO__xImage(OpenGLImageCache__uget_list(this), l_image)
                if (jexc != 0) {
    return 0
    }
            }
        }
        return l_image
    return 0
    return 0
}
func OpenGLImageCache__m_createImageFromInputStream_2__pOO(this int64, p_key int64, p_inputStream int64) int64 {
    var l_key int64 = p_key
    _ = l_key
    var l_inputStream int64 = p_inputStream
    _ = l_inputStream
        var l_cachedImage int64 = jm_getWithKey_1__hO__xAny(OpenGLImageCache__uget_imageCache(this), l_key)
        _ = l_cachedImage
        if (jexc != 0) {
    return 0
    }
        var l_image int64 = jm_encapsulate_1__hO__xImage(OpenGLImageCache__uget_preResourceImageUtil(this), l_cachedImage)
        _ = l_image
        if (jexc != 0) {
    return 0
    }
        {
            if jt(jb(l_image != NullImage__sget_NULL_IMAGE())) {
                jm_add_1__hO__xImage(OpenGLImageCache__uget_list(this), l_image)
                if (jexc != 0) {
    return 0
    }
            }
        }
        return l_image
    return 0
    return 0
}
func OpenGLImageCache__m_getGlP_0(this int64) int64 {
        return OpenGLImageCache__uget_gl(this)
    return 0
    return 0
}
func OpenGLImageCache__m_init_1__pO(this int64, p_image int64) int64 {
    var l_image int64 = p_image
    _ = l_image
        for {
            {
                if jt(jm_contains_1__hO__xImage(OpenGLImageCache__uget_list(this), l_image)) {
                    jthrow(RuntimeException__new_0())
                    if (jexc != 0) {
    break
    }
                }
                jm_add_1__hO__xImage(OpenGLImageCache__uget_list(this), l_image)
                if (jexc != 0) {
    break
    }
            }
            jm_add_1__hO__xImage(OpenGLImageCache__uget_renderer(this), l_image)
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_put_4__hSOSU(OpenGLImageCache__uget_logUtil(this), jgetf_EXCEPTION(OpenGLImageCache__uget_commonStrings(this)), this, jgetf_INIT(OpenGLImageCache__uget_commonStrings(this)), l_e)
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


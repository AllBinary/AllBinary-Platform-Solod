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
// jpackage org.allbinary.image

// jclass ImageCache extends ImageCacheBase
// jfield ImageCache commonStrings tsUtil
var ImageCache__sinit int64 = 0
var ImageCache__sv_NULL_IMAGE_CACHE int64 = 0
func ImageCache__sget_NULL_IMAGE_CACHE() int64 {
    ImageCache__clinit()
    return ImageCache__sv_NULL_IMAGE_CACHE
    return 0
}
func ImageCache__sset_NULL_IMAGE_CACHE(v int64) int64 {
    ImageCache__clinit()
    ImageCache__sv_NULL_IMAGE_CACHE = v
    return v
    return 0
}
func ImageCache__clinit() int64 {
    if (ImageCache__sinit != 0) {
        return 0
    }
    ImageCache__sinit = 1
    ImageCacheBase__clinit()
    ImageCache__sv_NULL_IMAGE_CACHE = ImageCache__new_0()
    return 0
    return 0
}
func ImageCache__initFields(this int64) int64 {
    ImageCache__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    ImageCache__uset_tsUtil(this, TsUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ImageCache__init_0(this int64) int64 {
    ImageCacheBase__init_0(this)
    if (jexc != 0) {
        return 0
    }
    ImageCache__initFields(this)
    return 0
    return 0
}
func ImageCache__new_0() int64 {
    ImageCache__clinit()
    var this int64 = jnew(jcid_ImageCache, jsize_ImageCache)
    _ = this
    ImageCache__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ImageCache__m_addListener_1__pO(this int64, p_renderer int64) int64 {
    var l_renderer int64 = p_renderer
    _ = l_renderer
    return 0
    return 0
}
func ImageCache__m_getIndex_1__pO(this int64, p_key int64) int64 {
    var l_key int64 = p_key
    _ = l_key
        var l_gdResources int64 = GDResources__s_getInstance_0()
        _ = l_gdResources
        if (jexc != 0) {
    return 0
    }
        var l_resourceStringArray int64 = jgetf_resourceStringArray(l_gdResources)
        _ = l_resourceStringArray
        var l_size int64 = jr_alen(l_resourceStringArray)
        _ = l_size
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N75556 bool = true
_ = jfirst_N75556
            for {
                if (!jfirst_N75556) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N75556 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            if jt(jb(jr_aget(l_resourceStringArray, l_index) == l_key)) {
                return l_index
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(ImageCache__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_0bcc918bbc4b, "unable to find key: ")), jm_toString_1__hO__xAny(StringUtil__s_getInstance_0(), l_key))), this, jgetf_RUN(ImageCache__uget_commonStrings(this)))
        if (jexc != 0) {
    return 0
    }
        jthrow(RuntimeException__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ImageCache__m_get_3__pSII(this int64, p_caller int64, p_width int64, p_height int64) int64 {
    var l_caller int64 = p_caller
    _ = l_caller
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
        var l_foundIndex int64 = jm_getIndexWH_2__hII(this, l_width, l_height)
        _ = l_foundIndex
        if (jexc != 0) {
    return 0
    }
        var l_image int64 = jm_getFromAvailable_3__hIII(this, l_foundIndex, l_width, l_height)
        _ = l_image
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_image == NullImage__sget_NULL_IMAGE())) {
            ImageCache__uset_volume(this, jladd(ImageCache__uget_volume(this), ji(l_width * l_height)))
            if jt(jb(ImageCache__uget_volume(this) > 32000)) {
                jm_gc_0(ImageCache__uget_tsUtil(this))
                if (jexc != 0) {
    return 0
    }
                ImageCache__uset_volume(this, 0)
            }
            l_image = jm_createImage_3__hSII(this, l_caller, l_width, l_height)
            if (jexc != 0) {
    return 0
    }
            var l_widths int64 = ImageCache__uget_widths(this)
            _ = l_widths
            if jt(jb(ImageCache__uget_nextIndex(this) > ji(jr_alen(l_widths) - 1))) {
                if jt(jb(l_foundIndex == (-1))) {
                    l_foundIndex = ImageCache__uget_nextIndex(this)
                    jr_aset(l_widths, ImageCache__uget_nextIndex(this), l_width)
                    if (jexc != 0) {
    return 0
    }
                    jr_aset(ImageCache__uget_heights(this), ImageCache__uget_nextIndex(this), l_height)
                    if (jexc != 0) {
    return 0
    }
                    ImageCache__uset_nextIndex(this, ji(ImageCache__uget_nextIndex(this) + 1))
                }
                jm_add_1__hO__xImage(jr_aget(ImageCache__uget_listOfList(this), l_foundIndex), l_image)
                if (jexc != 0) {
    return 0
    }
            }
        }
        return l_image
    return 0
    return 0
}
func ImageCache__m_getWithKey_1__pO(this int64, p_key int64) int64 {
    var l_key int64 = p_key
    _ = l_key
        var l_image int64 = jm_getImage_1__hO__xAny(this, l_key)
        _ = l_image
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_image == NullImage__sget_NULL_IMAGE())) {
            var l_resourceUtil int64 = ResourceUtil__s_getInstance_0()
            _ = l_resourceUtil
            if (jexc != 0) {
    return 0
    }
            var l_resourceInputStream int64 = jm_getResourceAsStream_1__hO__xString(l_resourceUtil, l_key)
            _ = l_resourceInputStream
            if (jexc != 0) {
    return 0
    }
            if jt(jb(l_resourceInputStream == 0)) {
                jthrow(RuntimeException__new_1(jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_ad9c3f23022e, "Image resource is not available for key: ")), jm_toString_1__hO__xAny(StringUtil__s_getInstance_0(), l_key)))))
                if (jexc != 0) {
    return 0
    }
            }
            for {
                l_image = jm_createImageFromInputStream_2__hOO__xAny_InputStream(this, l_key, l_resourceInputStream)
                if (jexc != 0) {
    break
    }
                break
            }
            if (jexc != 0 && (jr_catch(jcid_Exception))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                jm_put_4__hSOSU(ImageCache__uget_logUtil(this), jr_literal(&jls_3104235972e9, "Exception: Trying Again After GC"), this, jgetf_GET(ImageCache__uget_commonStrings(this)), l_e)
                if (jexc != 0) {
    return 0
    }
                jm_putF_3__hSOS(ImageCache__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_d4e1bfc284e2, "InputStream: ")), jm_toString_1__hO__xInputStream(StringUtil__s_getInstance_0(), l_resourceInputStream))), this, jgetf_GET(ImageCache__uget_commonStrings(this)))
                if (jexc != 0) {
    return 0
    }
                jm_gc_0(ImageCache__uget_tsUtil(this))
                if (jexc != 0) {
    return 0
    }
                jm_gc_0(ImageCache__uget_tsUtil(this))
                if (jexc != 0) {
    return 0
    }
                jm_putF_3__hSOS(ImageCache__uget_logUtil(this), Memory__s_getInfo_0(), this, jgetf_GET(ImageCache__uget_commonStrings(this)))
                if (jexc != 0) {
    return 0
    }
                Thread__s_sleep_1__hI(100)
                if (jexc != 0) {
    return 0
    }
                l_image = jm_createImageFromInputStream_2__hOO__xAny_InputStream(this, l_key, l_resourceInputStream)
                if (jexc != 0) {
    return 0
    }
            }
            if (jexc != 0) {
    return 0
    }
            if jt(J2MEUtil__s_isHTML_0()) {
            } else {
                jm_close_0(l_resourceInputStream)
                if (jexc != 0) {
    return 0
    }
            }
            jm_put_2__hOO__xAny_Image(ImageCache__uget_hashtable(this), l_key, l_image)
            if (jexc != 0) {
    return 0
    }
        }
        return l_image
    return 0
    return 0
}
func ImageCache__m_loadImageForAnimation_0(this int64) int64 {
    return 0
    return 0
}
func ImageCache__m_progressEnded_0(this int64) int64 {
    return 0
    return 0
}
func ImageCache__m_runTask_0(this int64) int64 {
    return 0
    return 0
}
func ImageCache__m_isLazy_0(this int64) int64 {
        return 0
    return 0
    return 0
}
var jls_0bcc918bbc4b int64 = 0
var jls_ad9c3f23022e int64 = 0
var jls_3104235972e9 int64 = 0
var jls_d4e1bfc284e2 int64 = 0


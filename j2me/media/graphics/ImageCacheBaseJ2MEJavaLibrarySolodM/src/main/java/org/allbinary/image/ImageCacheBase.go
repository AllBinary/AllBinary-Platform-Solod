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

// jclass ImageCacheBase extends Object
// jfield ImageCacheBase logUtil imageFactory hashtable SIZE widths heights listOfList availableListOfList volume nextIndex
var ImageCacheBase__sinit int64 = 0
func ImageCacheBase__clinit() int64 {
    if (ImageCacheBase__sinit != 0) {
        return 0
    }
    ImageCacheBase__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func ImageCacheBase__initFields(this int64) int64 {
    ImageCacheBase__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    ImageCacheBase__uset_imageFactory(this, ImageFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    ImageCacheBase__uset_hashtable(this, jm_createHashtable_0(StdUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    ImageCacheBase__uset_SIZE(this, 128)
    if (jexc != 0) {
        return 0
    }
    ImageCacheBase__uset_widths(this, jr_newArray(ImageCacheBase__uget_SIZE(this)))
    if (jexc != 0) {
        return 0
    }
    ImageCacheBase__uset_heights(this, jr_newArray(ImageCacheBase__uget_SIZE(this)))
    if (jexc != 0) {
        return 0
    }
    ImageCacheBase__uset_listOfList(this, jr_newArray(ImageCacheBase__uget_SIZE(this)))
    if (jexc != 0) {
        return 0
    }
    ImageCacheBase__uset_availableListOfList(this, jr_newArray(ImageCacheBase__uget_SIZE(this)))
    if (jexc != 0) {
        return 0
    }
    ImageCacheBase__uset_volume(this, 0)
    if (jexc != 0) {
        return 0
    }
    ImageCacheBase__uset_nextIndex(this, 0)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ImageCacheBase__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    ImageCacheBase__initFields(this)
        {
            var l_index int64 = ji(jr_alen(ImageCacheBase__uget_listOfList(this)) - 1)
        _ = l_index
            var jfirst_N74824 bool = true
_ = jfirst_N74824
            for {
                if (!jfirst_N74824) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N74824 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            jr_aset(ImageCacheBase__uget_listOfList(this), l_index, BasicArrayListD__new_0())
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = ji(jr_alen(ImageCacheBase__uget_availableListOfList(this)) - 1)
        _ = l_index
            var jfirst_N74966 bool = true
_ = jfirst_N74966
            for {
                if (!jfirst_N74966) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N74966 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            jr_aset(ImageCacheBase__uget_availableListOfList(this), l_index, BasicArrayListD__new_0())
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
func ImageCacheBase__new_0() int64 {
    ImageCacheBase__clinit()
    var this int64 = jnew(jcid_ImageCacheBase, jsize_ImageCacheBase)
    _ = this
    ImageCacheBase__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ImageCacheBase__m_getImage_1__pO(this int64, p_resourceId int64) int64 {
    var l_resourceId int64 = p_resourceId
    _ = l_resourceId
        var l_imageCanBeNull int64 = jm_get_1__hO__xAny(ImageCacheBase__uget_hashtable(this), l_resourceId)
        _ = l_imageCanBeNull
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_imageCanBeNull == 0)) {
            return NullImage__sget_NULL_IMAGE()
        }
        return l_imageCanBeNull
    return 0
    return 0
}
func ImageCacheBase__m_releaseAll_0(this int64) int64 {
        {
            var l_index int64 = ji(jr_alen(ImageCacheBase__uget_listOfList(this)) - 1)
        _ = l_index
            var jfirst_N75322 bool = true
_ = jfirst_N75322
            for {
                if (!jfirst_N75322) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N75322 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            jm_clear_0(jr_aget(ImageCacheBase__uget_availableListOfList(this), l_index))
            if (jexc != 0) {
    break
    }
            jm_addAllList_1__hO(jr_aget(ImageCacheBase__uget_availableListOfList(this), l_index), jr_aget(ImageCacheBase__uget_listOfList(this), l_index))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(ImageCacheBase__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_8bd67402b175, "ImageCache: ")), jm_toString_0(this))), this, jr_literal(&jls_e3364df0d6e5, "releaseAll"))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ImageCacheBase__m_getIndexWH_2__pII(this int64, p_width int64, p_height int64) int64 {
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
        var l_foundIndex int64 = (-1)
        _ = l_foundIndex
        var l_size int64 = jr_alen(ImageCacheBase__uget_widths(this))
        _ = l_size
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N75701 bool = true
_ = jfirst_N75701
            for {
                if (!jfirst_N75701) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N75701 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            if jt(jb(jt(jb(jr_aget(ImageCacheBase__uget_widths(this), l_index) == l_width)) && jt(jb(jr_aget(ImageCacheBase__uget_heights(this), l_index) == l_height)))) {
                l_foundIndex = l_index
                return l_foundIndex
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return l_foundIndex
    return 0
    return 0
}
func ImageCacheBase__m_getFromAvailable_3__pIII(this int64, p_foundIndex int64, p_width int64, p_height int64) int64 {
    var l_foundIndex int64 = p_foundIndex
    _ = l_foundIndex
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
        if jt(jb(l_foundIndex != (-1))) {
            if jt(jb(jm_size_0(jr_aget(ImageCacheBase__uget_availableListOfList(this), l_foundIndex)) > 0)) {
                var l_list int64 = jr_aget(ImageCacheBase__uget_availableListOfList(this), l_foundIndex)
                _ = l_list
                if (jexc != 0) {
    return 0
    }
                return jm_removeAt_1__hI(l_list, ji(jm_size_0(l_list) - 1))
            }
        }
        return NullImage__sget_NULL_IMAGE()
    return 0
    return 0
}
func ImageCacheBase__m_get_3__pSII(this int64, p_caller int64, p_width int64, p_height int64) int64 {
    var l_caller int64 = p_caller
    _ = l_caller
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
        jthrow(RuntimeException__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ImageCacheBase__m_getWithKey_1__pO(this int64, p_key int64) int64 {
    var l_key int64 = p_key
    _ = l_key
        jthrow(RuntimeException__new_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ImageCacheBase__m_createImage_3__pSII(this int64, p_caller int64, p_width int64, p_height int64) int64 {
    var l_caller int64 = p_caller
    _ = l_caller
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
        return jm_createImage_3__hSII(ImageCacheBase__uget_imageFactory(this), l_caller, l_width, l_height)
    return 0
    return 0
}
func ImageCacheBase__m_createImageFromInputStream_2__pOO(this int64, p_key int64, p_inputStream int64) int64 {
    var l_key int64 = p_key
    _ = l_key
    var l_inputStream int64 = p_inputStream
    _ = l_inputStream
        return jm_createImageFromInputStream_2__hOO__xAny_InputStream(ImageCacheBase__uget_imageFactory(this), l_key, l_inputStream)
    return 0
    return 0
}
func ImageCacheBase__m_toString_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = ji(ImageCacheBase__uget_nextIndex(this) - 1)
        _ = l_index
            var jfirst_N76842 bool = true
_ = jfirst_N76842
            for {
                if (!jfirst_N76842) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N76842 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            var l_width int64 = jr_aget(ImageCacheBase__uget_widths(this), l_index)
            _ = l_width
            if (jexc != 0) {
    break
    }
            var l_height int64 = jr_aget(ImageCacheBase__uget_heights(this), l_index)
            _ = l_height
            if (jexc != 0) {
    break
    }
            var l_total int64 = jm_size_0(jr_aget(ImageCacheBase__uget_listOfList(this), l_index))
            _ = l_total
            if (jexc != 0) {
    break
    }
            var l_totalAvailable int64 = jm_size_0(jr_aget(ImageCacheBase__uget_availableListOfList(this), l_index))
            _ = l_totalAvailable
            if (jexc != 0) {
    break
    }
            jm_append_1__hS(l_stringBuffer, jr_literal(&jls_42032717417b, " w: "))
            if (jexc != 0) {
    break
    }
            jm_appendint_1__hI(l_stringBuffer, l_width)
            if (jexc != 0) {
    break
    }
            jm_append_1__hS(l_stringBuffer, jr_literal(&jls_62e4799e70c7, " h: "))
            if (jexc != 0) {
    break
    }
            jm_appendint_1__hI(l_stringBuffer, l_height)
            if (jexc != 0) {
    break
    }
            jm_append_1__hS(l_stringBuffer, jgetf_SPACE(CommonSeps__s_getInstance_0()))
            if (jexc != 0) {
    break
    }
            jm_append_1__hS(l_stringBuffer, jgetf_TOTAL_LABEL(CommonLabels__s_getInstance_0()))
            if (jexc != 0) {
    break
    }
            jm_appendint_1__hI(l_stringBuffer, l_total)
            if (jexc != 0) {
    break
    }
            jm_append_1__hS(l_stringBuffer, jr_literal(&jls_6b11c49a2d26, " available: "))
            if (jexc != 0) {
    break
    }
            jm_appendint_1__hI(l_stringBuffer, l_totalAvailable)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
func ImageCacheBase__m_getHashtableP_0(this int64) int64 {
        return ImageCacheBase__uget_hashtable(this)
    return 0
    return 0
}
func ImageCacheBase__m_init_1__pO(this int64, p_image int64) int64 {
    var l_image int64 = p_image
    _ = l_image
    return 0
    return 0
}
func ImageCacheBase__m_initProgress_0(this int64) int64 {
    return 0
    return 0
}
var jls_8bd67402b175 int64 = 0
var jls_e3364df0d6e5 int64 = 0
var jls_42032717417b int64 = 0
var jls_62e4799e70c7 int64 = 0
var jls_6b11c49a2d26 int64 = 0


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

// jclass ImageTypeUtil extends Object
// jfield ImageTypeUtil PNG JPG GIF list
var ImageTypeUtil__sinit int64 = 0
var ImageTypeUtil__sv_SINGLETON int64 = 0
func ImageTypeUtil__sget_SINGLETON() int64 {
    ImageTypeUtil__clinit()
    return ImageTypeUtil__sv_SINGLETON
    return 0
}
func ImageTypeUtil__sset_SINGLETON(v int64) int64 {
    ImageTypeUtil__clinit()
    ImageTypeUtil__sv_SINGLETON = v
    return v
    return 0
}
func ImageTypeUtil__clinit() int64 {
    if (ImageTypeUtil__sinit != 0) {
        return 0
    }
    ImageTypeUtil__sinit = 1
    Object__clinit()
    ImageTypeUtil__sv_SINGLETON = ImageTypeUtil__new_0()
    return 0
    return 0
}
func ImageTypeUtil__initFields(this int64) int64 {
    ImageTypeUtil__uset_PNG(this, jr_literal(&jls_db88924569b9, "png"))
    if (jexc != 0) {
        return 0
    }
    ImageTypeUtil__uset_JPG(this, jr_literal(&jls_c0e7d3d3780b, "jpg"))
    if (jexc != 0) {
        return 0
    }
    ImageTypeUtil__uset_GIF(this, jr_literal(&jls_8678f3b06e30, "gif"))
    if (jexc != 0) {
        return 0
    }
    ImageTypeUtil__uset_list(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ImageTypeUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    ImageTypeUtil__initFields(this)
        jm_add_1__hS(ImageTypeUtil__uget_list(this), ImageTypeUtil__uget_JPG(this))
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hS(ImageTypeUtil__uget_list(this), ImageTypeUtil__uget_GIF(this))
        if (jexc != 0) {
    return 0
    }
        jm_add_1__hS(ImageTypeUtil__uget_list(this), ImageTypeUtil__uget_PNG(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ImageTypeUtil__new_0() int64 {
    ImageTypeUtil__clinit()
    var this int64 = jnew(jcid_ImageTypeUtil, jsize_ImageTypeUtil)
    _ = this
    ImageTypeUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ImageTypeUtil__m_isSupported_1__pS(this int64, p_mediaFileType int64) int64 {
    var l_mediaFileType int64 = p_mediaFileType
    _ = l_mediaFileType
        l_mediaFileType = jm_toLowerCase_0(l_mediaFileType)
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = ji(jm_size_0(ImageTypeUtil__uget_list(this)) - 1)
        _ = l_index
            var jfirst_N66672 bool = true
_ = jfirst_N66672
            for {
                if (!jfirst_N66672) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N66672 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            var l_name int64 = jm_get_1__hI(ImageTypeUtil__uget_list(this), l_index)
            _ = l_name
            if (jexc != 0) {
    break
    }
            if jt(jb(jm_compareTo_1__hS(l_mediaFileType, l_name) == 0)) {
                return 1
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return 0
    return 0
    return 0
}
func ImageTypeUtil__s_getInstance_0() int64 {
    ImageTypeUtil__clinit()
        return ImageTypeUtil__sget_SINGLETON()
    return 0
    return 0
}
var jls_db88924569b9 int64 = 0
var jls_c0e7d3d3780b int64 = 0
var jls_8678f3b06e30 int64 = 0


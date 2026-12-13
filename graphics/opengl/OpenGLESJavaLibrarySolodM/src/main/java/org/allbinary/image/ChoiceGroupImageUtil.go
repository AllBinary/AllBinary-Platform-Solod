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

// jclass ChoiceGroupImageUtil extends Object
var ChoiceGroupImageUtil__sinit int64 = 0
var ChoiceGroupImageUtil__sv_instance int64 = 0
func ChoiceGroupImageUtil__sget_instance() int64 {
    ChoiceGroupImageUtil__clinit()
    return ChoiceGroupImageUtil__sv_instance
    return 0
}
func ChoiceGroupImageUtil__sset_instance(v int64) int64 {
    ChoiceGroupImageUtil__clinit()
    ChoiceGroupImageUtil__sv_instance = v
    return v
    return 0
}
func ChoiceGroupImageUtil__clinit() int64 {
    if (ChoiceGroupImageUtil__sinit != 0) {
        return 0
    }
    ChoiceGroupImageUtil__sinit = 1
    Object__clinit()
    ChoiceGroupImageUtil__sv_instance = ChoiceGroupImageUtil__new_0()
    return 0
    return 0
}
func ChoiceGroupImageUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func ChoiceGroupImageUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return ChoiceGroupImageUtil__initFields(this)
    return 0
}
func ChoiceGroupImageUtil__new_0() int64 {
    ChoiceGroupImageUtil__clinit()
    var this int64 = jnew(jcid_ChoiceGroupImageUtil, jsize_ChoiceGroupImageUtil)
    _ = this
    ChoiceGroupImageUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ChoiceGroupImageUtil__s_getInstance_0() int64 {
    ChoiceGroupImageUtil__clinit()
        return ChoiceGroupImageUtil__sget_instance()
    return 0
    return 0
}
func ChoiceGroupImageUtil__m_init_0(this int64) int64 {
        var l_features int64 = Features__s_getInstance_0()
        _ = l_features
        if (jexc != 0) {
    return 0
    }
        var l_choiceGroupFactory int64 = ChoiceGroupImageFactory__s_getInstance_0()
        _ = l_choiceGroupFactory
        if (jexc != 0) {
    return 0
    }
        var l_imageArray int64 = jm_getImageArray_0(l_choiceGroupFactory)
        _ = l_imageArray
        if (jexc != 0) {
    return 0
    }
        if jt(jm_isDefault_1__hU(l_features, jgetf_OPENGL(OpenGLFeatureFactory__s_getInstance_0()))) {
            var l_preResourceImageUtil int64 = PreResourceImageUtil__s_getInstance_0()
            _ = l_preResourceImageUtil
            if (jexc != 0) {
    return 0
    }
            var l_size int64 = jr_alen(l_imageArray)
            _ = l_size
            {
                var l_index int64 = 0
            _ = l_index
                var jfirst_N71876 bool = true
_ = jfirst_N71876
                for {
                    if (!jfirst_N71876) {
                        l_index = ji(l_index + 1)
                    }
                    jfirst_N71876 = false
                    if (!jt(jb(l_index < l_size))) {
                        break
                    }
                jr_aset(l_imageArray, l_index, jm_encapsulate_1__hO(l_preResourceImageUtil, jr_aget(l_imageArray, l_index)))
                if (jexc != 0) {
    break
    }
                }
            }
            if (jexc != 0) {
    return 0
    }
            jm_init_1__hA(l_choiceGroupFactory, l_imageArray)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func ChoiceGroupImageUtil__m_update_1__pO__xGL(this int64, p_gl int64) int64 {
    var l_gl int64 = p_gl
    _ = l_gl
        var l_features int64 = Features__s_getInstance_0()
        _ = l_features
        if (jexc != 0) {
    return 0
    }
        var l_choiceGroupFactory int64 = ChoiceGroupImageFactory__s_getInstance_0()
        _ = l_choiceGroupFactory
        if (jexc != 0) {
    return 0
    }
        var l_imageArray int64 = jm_getImageArray_0(l_choiceGroupFactory)
        _ = l_imageArray
        if (jexc != 0) {
    return 0
    }
        if jt(jm_isDefault_1__hU(l_features, jgetf_OPENGL(OpenGLFeatureFactory__s_getInstance_0()))) {
            var l_preResourceImageUtil int64 = PreResourceImageUtil__s_getInstance_0()
            _ = l_preResourceImageUtil
            if (jexc != 0) {
    return 0
    }
            var l_size int64 = jr_alen(l_imageArray)
            _ = l_size
            {
                var l_index int64 = 0
            _ = l_index
                var jfirst_N72379 bool = true
_ = jfirst_N72379
                for {
                    if (!jfirst_N72379) {
                        l_index = ji(l_index + 1)
                    }
                    jfirst_N72379 = false
                    if (!jt(jb(l_index < l_size))) {
                        break
                    }
                jm_updateGL_2__hOO(l_preResourceImageUtil, l_gl, jr_aget(l_imageArray, l_index))
                if (jexc != 0) {
    break
    }
                }
            }
            if (jexc != 0) {
    return 0
    }
        }
        jm_init_1__hA(l_choiceGroupFactory, l_imageArray)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func ChoiceGroupImageUtil__m_update_1__pO__xGraphics(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        var l_features int64 = Features__s_getInstance_0()
        _ = l_features
        if (jexc != 0) {
    return 0
    }
        var l_choiceGroupFactory int64 = ChoiceGroupImageFactory__s_getInstance_0()
        _ = l_choiceGroupFactory
        if (jexc != 0) {
    return 0
    }
        var l_imageArray int64 = jm_getImageArray_0(l_choiceGroupFactory)
        _ = l_imageArray
        if (jexc != 0) {
    return 0
    }
        if jt(jm_isDefault_1__hU(l_features, jgetf_OPENGL(OpenGLFeatureFactory__s_getInstance_0()))) {
            var l_preResourceImageUtil int64 = PreResourceImageUtil__s_getInstance_0()
            _ = l_preResourceImageUtil
            if (jexc != 0) {
    return 0
    }
            var l_size int64 = jr_alen(l_imageArray)
            _ = l_size
            {
                var l_index int64 = 0
            _ = l_index
                var jfirst_N72885 bool = true
_ = jfirst_N72885
                for {
                    if (!jfirst_N72885) {
                        l_index = ji(l_index + 1)
                    }
                    jfirst_N72885 = false
                    if (!jt(jb(l_index < l_size))) {
                        break
                    }
                jm_update_2__hOO(l_preResourceImageUtil, l_graphics, jr_aget(l_imageArray, l_index))
                if (jexc != 0) {
    break
    }
                }
            }
            if (jexc != 0) {
    return 0
    }
        }
        jm_init_1__hA(l_choiceGroupFactory, l_imageArray)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}


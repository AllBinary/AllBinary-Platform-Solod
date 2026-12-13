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
// jpackage org.allbinary.game.layer.resources

// jclass GameGraphicsResourceUtil extends Object
// jfield GameGraphicsResourceUtil logUtil SPRITE QUARTER name
var GameGraphicsResourceUtil__sinit int64 = 0
var GameGraphicsResourceUtil__sv_instance int64 = 0
func GameGraphicsResourceUtil__sget_instance() int64 {
    GameGraphicsResourceUtil__clinit()
    return GameGraphicsResourceUtil__sv_instance
    return 0
}
func GameGraphicsResourceUtil__sset_instance(v int64) int64 {
    GameGraphicsResourceUtil__clinit()
    GameGraphicsResourceUtil__sv_instance = v
    return v
    return 0
}
func GameGraphicsResourceUtil__clinit() int64 {
    if (GameGraphicsResourceUtil__sinit != 0) {
        return 0
    }
    GameGraphicsResourceUtil__sinit = 1
    Object__clinit()
    GameGraphicsResourceUtil__sv_instance = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    return 0
    return 0
}
func GameGraphicsResourceUtil__initFields(this int64) int64 {
    GameGraphicsResourceUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    GameGraphicsResourceUtil__uset_SPRITE(this, jr_literal(&jls_a3f8c1d3132f, "_sprite"))
    if (jexc != 0) {
        return 0
    }
    GameGraphicsResourceUtil__uset_QUARTER(this, jr_literal(&jls_c14b9504ebf2, "_quarter"))
    if (jexc != 0) {
        return 0
    }
    GameGraphicsResourceUtil__uset_name(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GameGraphicsResourceUtil__s_getInstance_0() int64 {
    GameGraphicsResourceUtil__clinit()
        if jt(jb(GameGraphicsResourceUtil__sget_instance() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))) {
            GameGraphicsResourceUtil__sset_instance(GameGraphicsResourceUtil__new_0())
            if (jexc != 0) {
    return 0
    }
        }
        return GameGraphicsResourceUtil__sget_instance()
    return 0
    return 0
}
func GameGraphicsResourceUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    GameGraphicsResourceUtil__initFields(this)
        for {
            GameGraphicsResourceUtil__uset_name(this, jm_getString_0(this))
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
            jm_put_4__hSOSU(GameGraphicsResourceUtil__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_CONSTRUCTOR(l_commonStrings), l_e)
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
func GameGraphicsResourceUtil__new_0() int64 {
    GameGraphicsResourceUtil__clinit()
    var this int64 = jnew(jcid_GameGraphicsResourceUtil, jsize_GameGraphicsResourceUtil)
    _ = this
    GameGraphicsResourceUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameGraphicsResourceUtil__m_getString_0(this int64) int64 {
        var l_graphicsFeatureFactory int64 = GraphicsFeatureFactory__s_getInstance_0()
        _ = l_graphicsFeatureFactory
        if (jexc != 0) {
    return 0
    }
        var l_graphicsFeature int64 = jgetf_NONE(l_graphicsFeatureFactory)
        _ = l_graphicsFeature
        var l_features int64 = Features__s_getInstance_0()
        _ = l_features
        if (jexc != 0) {
    return 0
    }
        if jt(jm_isFeature_1__hU(l_features, jgetf_IMAGE_TO_ARRAY_GRAPHICS(l_graphicsFeatureFactory))) {
            l_graphicsFeature = jgetf_IMAGE_TO_ARRAY_GRAPHICS(l_graphicsFeatureFactory)
        } else if jt(jm_isFeature_1__hU(l_features, jgetf_SPRITE_FULL_GRAPHICS(l_graphicsFeatureFactory))) {
            l_graphicsFeature = jgetf_SPRITE_FULL_GRAPHICS(l_graphicsFeatureFactory)
        } else if jt(jm_isFeature_1__hU(l_features, jgetf_SPRITE_QUARTER_ROTATION_GRAPHICS(l_graphicsFeatureFactory))) {
            l_graphicsFeature = jgetf_SPRITE_QUARTER_ROTATION_GRAPHICS(l_graphicsFeatureFactory)
        } else if jt(jm_isFeature_1__hU(l_features, jgetf_IMAGE_ROTATION_ON_THE_FLY(l_graphicsFeatureFactory))) {
            l_graphicsFeature = jgetf_IMAGE_ROTATION_ON_THE_FLY(l_graphicsFeatureFactory)
        }
        return jm_getStringForFeature_1__hO__xGraphicsFeature(this, l_graphicsFeature)
    return 0
    return 0
}
func GameGraphicsResourceUtil__m_getStringForFeature_1__pO(this int64, p_graphicsFeature int64) int64 {
    var l_graphicsFeature int64 = p_graphicsFeature
    _ = l_graphicsFeature
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        var l_graphicsFeatureFactory int64 = GraphicsFeatureFactory__s_getInstance_0()
        _ = l_graphicsFeatureFactory
        if (jexc != 0) {
    return 0
    }
        jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
        if (jexc != 0) {
    return 0
    }
        var l_features int64 = Features__s_getInstance_0()
        _ = l_features
        if (jexc != 0) {
    return 0
    }
        if jt(jm_isFeature_1__hU(l_features, jgetf_VECTOR_GRAPHICS(l_graphicsFeatureFactory))) {
        } else if jt(jm_isFeature_1__hU(l_features, jgetf_IMAGE_GRAPHICS(l_graphicsFeatureFactory))) {
            if jt(jb(jt(jb(l_graphicsFeature == jgetf_IMAGE_TO_ARRAY_GRAPHICS(l_graphicsFeatureFactory))) || jt(jb(l_graphicsFeature == jgetf_IMAGE_ROTATION_ON_THE_FLY(l_graphicsFeatureFactory))))) {
            } else if jt(jb(l_graphicsFeature == jgetf_SPRITE_FULL_GRAPHICS(l_graphicsFeatureFactory))) {
                jm_append_1__hS(l_stringBuffer, GameGraphicsResourceUtil__uget_SPRITE(this))
                if (jexc != 0) {
    return 0
    }
            } else if jt(jb(l_graphicsFeature == jgetf_SPRITE_QUARTER_ROTATION_GRAPHICS(l_graphicsFeatureFactory))) {
                jm_append_1__hS(l_stringBuffer, GameGraphicsResourceUtil__uget_QUARTER(this))
                if (jexc != 0) {
    return 0
    }
                jm_append_1__hS(l_stringBuffer, GameGraphicsResourceUtil__uget_SPRITE(this))
                if (jexc != 0) {
    return 0
    }
            } else {
                jthrow(Exception__new_1(jr_literal(&jls_c647404b801e, "None/Unknown Sub Image Resource Type Specified")))
                if (jexc != 0) {
    return 0
    }
            }
        } else if jt(jm_isAnyThreed_0(OpenGLFeatureUtil__s_getInstance_0())) {
            jm_append_1__hS(l_stringBuffer, jgetf_OBJ_MODEL(CanvasStrings__s_getInstance_0()))
            if (jexc != 0) {
    return 0
    }
        } else {
            jthrow(Exception__new_1(jr_literal(&jls_6543bb07216c, "None/Unknown Main Image Resource Type Specified")))
            if (jexc != 0) {
    return 0
    }
        }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
func GameGraphicsResourceUtil__m_getName_0(this int64) int64 {
        return GameGraphicsResourceUtil__uget_name(this)
    return 0
    return 0
}
var jls_a3f8c1d3132f int64 = 0
var jls_c14b9504ebf2 int64 = 0
var jls_c647404b801e int64 = 0
var jls_6543bb07216c int64 = 0


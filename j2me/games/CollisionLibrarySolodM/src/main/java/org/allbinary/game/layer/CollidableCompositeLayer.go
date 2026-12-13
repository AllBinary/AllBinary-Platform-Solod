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
// jpackage org.allbinary.game.layer

// jclass CollidableCompositeLayer extends AllBinaryGameLayer implements CollidableInterfaceCompositeInterface
// jfield CollidableCompositeLayer collidableInferface
var CollidableCompositeLayer__sinit int64 = 0
var CollidableCompositeLayer__sv_NULL_COLLIDABLE_COMPOSITE_LAYER int64 = 0
func CollidableCompositeLayer__sget_NULL_COLLIDABLE_COMPOSITE_LAYER() int64 {
    CollidableCompositeLayer__clinit()
    return CollidableCompositeLayer__sv_NULL_COLLIDABLE_COMPOSITE_LAYER
    return 0
}
func CollidableCompositeLayer__sset_NULL_COLLIDABLE_COMPOSITE_LAYER(v int64) int64 {
    CollidableCompositeLayer__clinit()
    CollidableCompositeLayer__sv_NULL_COLLIDABLE_COMPOSITE_LAYER = v
    return v
    return 0
}
func CollidableCompositeLayer__clinit() int64 {
    if (CollidableCompositeLayer__sinit != 0) {
        return 0
    }
    CollidableCompositeLayer__sinit = 1
    AllBinaryGameLayer__clinit()
    CollidableCompositeLayer__sv_NULL_COLLIDABLE_COMPOSITE_LAYER = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    return 0
    return 0
}
func CollidableCompositeLayer__initFields(this int64) int64 {
    CollidableCompositeLayer__uset_collidableInferface(this, jm_createBehavior_0(CollidableNeverCollideBehaviorFactory__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func CollidableCompositeLayer__s_getNullInstance_0() int64 {
    CollidableCompositeLayer__clinit()
        if jt(jb(CollidableCompositeLayer__sget_NULL_COLLIDABLE_COMPOSITE_LAYER() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))) {
            CollidableCompositeLayer__sset_NULL_COLLIDABLE_COMPOSITE_LAYER(CollidableCompositeLayer__new_4(jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), RectangleFactory__sget_SINGLETON(), ViewPositionBase__sget_NULL_VIEW_POSITION(), CollidableNeverCollideBehaviorFactory__s_getInstance_0()))
            if (jexc != 0) {
    return 0
    }
        }
        return CollidableCompositeLayer__sget_NULL_COLLIDABLE_COMPOSITE_LAYER()
    return 0
    return 0
}
func CollidableCompositeLayer__init_4(this int64, p_name int64, p_layerInfo int64, p_viewPosition int64, p_collidableBaseBehaviorFactory int64) int64 {
    var l_name int64 = p_name
    _ = l_name
    var l_layerInfo int64 = p_layerInfo
    _ = l_layerInfo
    var l_viewPosition int64 = p_viewPosition
    _ = l_viewPosition
    var l_collidableBaseBehaviorFactory int64 = p_collidableBaseBehaviorFactory
    _ = l_collidableBaseBehaviorFactory
        AllBinaryGameLayer__init_3(this, l_name, l_layerInfo, l_viewPosition)
        if (jexc != 0) {
    return 0
    }
        CollidableCompositeLayer__initFields(this)
        if jt(jb(l_collidableBaseBehaviorFactory != CollidableNeverCollideBehaviorFactory__s_getInstance_0())) {
            jm_setCollidableInferface_1__hU(this, jm_createBehavior_0(l_collidableBaseBehaviorFactory))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func CollidableCompositeLayer__new_4(p_name int64, p_layerInfo int64, p_viewPosition int64, p_collidableBaseBehaviorFactory int64) int64 {
    CollidableCompositeLayer__clinit()
    var this int64 = jnew(jcid_CollidableCompositeLayer, jsize_CollidableCompositeLayer)
    _ = this
    CollidableCompositeLayer__init_4(this, p_name, p_layerInfo, p_viewPosition, p_collidableBaseBehaviorFactory)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CollidableCompositeLayer__m_getArtificialIntelligenceInterface_0(this int64) int64 {
        ForcedLogUtil__s_log_2__hSO(jgetf_NOT_IMPLEMENTED(CollidableCompositeLayer__uget_commonStrings(this)), this)
        if (jexc != 0) {
    return 0
    }
        return ArtificialIntelligence__s_getInstance_0()
    return 0
    return 0
}
func CollidableCompositeLayer__m_getCollidableInferface_0(this int64) int64 {
        return CollidableCompositeLayer__uget_collidableInferface(this)
    return 0
    return 0
}
func CollidableCompositeLayer__m_setCollidableInferface_1__pO(this int64, p_collidableInferface int64) int64 {
    var l_collidableInferface int64 = p_collidableInferface
    _ = l_collidableInferface
        CollidableCompositeLayer__uset_collidableInferface(this, l_collidableInferface)
    return 0
    return 0
}
func CollidableCompositeLayer__m_implmentsCollidableInterface_0(this int64) int64 {
        return 1
    return 0
    return 0
}
func CollidableCompositeLayer__m_toStringAppend_1__pO(this int64, p_stringBuffer int64) int64 {
    var l_stringBuffer int64 = p_stringBuffer
    _ = l_stringBuffer
        var l_commonSeps int64 = CommonSeps__s_getInstance_0()
        _ = l_commonSeps
        if (jexc != 0) {
    return 0
    }
        AllBinaryGameLayer__m_toStringAppend_1__hO__xStringMaker(this, l_stringBuffer)
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_NEW_LINE(l_commonSeps))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_0(jm_getCollidableInferface_0(this)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CollidableCompositeLayer__m_toString_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_toStringAppend_1__hO__xStringMaker(this, l_stringBuffer)
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}


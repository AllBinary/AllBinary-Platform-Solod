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
// jpackage org.allbinary.game.ag.ai

// jclass ThrustAIVisitor extends Visitor
// jfield ThrustAIVisitor logUtil TRUE
var ThrustAIVisitor__sinit int64 = 0
func ThrustAIVisitor__clinit() int64 {
    if (ThrustAIVisitor__sinit != 0) {
        return 0
    }
    ThrustAIVisitor__sinit = 1
    Visitor__clinit()
    return 0
    return 0
}
func ThrustAIVisitor__initFields(this int64) int64 {
    ThrustAIVisitor__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    ThrustAIVisitor__uset_TRUE(this, jgetf_TRUE(BooleanFactory__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ThrustAIVisitor__init_0(this int64) int64 {
    Visitor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    ThrustAIVisitor__initFields(this)
    return 0
    return 0
}
func ThrustAIVisitor__new_0() int64 {
    ThrustAIVisitor__clinit()
    var this int64 = jnew(jcid_ThrustAIVisitor, jsize_ThrustAIVisitor)
    _ = this
    ThrustAIVisitor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ThrustAIVisitor__m_visit_1__pO(this int64, p_anyType int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
        for {
            var l_basicAI int64 = l_anyType
            _ = l_basicAI
            jm_processKeyAI_1__hU(l_basicAI, Canvas__sget_UP())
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
            jm_put_4__hSOSU(ThrustAIVisitor__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_VISIT(l_commonStrings), l_e)
            if (jexc != 0) {
    return 0
    }
        }
        if (jexc != 0) {
    return 0
    }
        return ThrustAIVisitor__uget_TRUE(this)
    return 0
    return 0
}


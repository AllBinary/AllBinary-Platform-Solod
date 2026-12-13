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
// jpackage org.allbinary.graphics.form.item.validation

// jclass TextItemNumberVisitor extends Visitor
// jfield TextItemNumberVisitor logUtil
var TextItemNumberVisitor__sinit int64 = 0
func TextItemNumberVisitor__clinit() int64 {
    if (TextItemNumberVisitor__sinit != 0) {
        return 0
    }
    TextItemNumberVisitor__sinit = 1
    Visitor__clinit()
    return 0
    return 0
}
func TextItemNumberVisitor__initFields(this int64) int64 {
    TextItemNumberVisitor__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func TextItemNumberVisitor__init_0(this int64) int64 {
    Visitor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    TextItemNumberVisitor__initFields(this)
    return 0
    return 0
}
func TextItemNumberVisitor__new_0() int64 {
    TextItemNumberVisitor__clinit()
    var this int64 = jnew(jcid_TextItemNumberVisitor, jsize_TextItemNumberVisitor)
    _ = this
    TextItemNumberVisitor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func TextItemNumberVisitor__m_visit_1__pO(this int64, p_anyType int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
        var l_value int64 = l_anyType
        _ = l_value
        if jt(jb(jm_length_0(l_value) < 2)) {
            var l_stringValidationUtil int64 = StringValidationUtil__s_getInstance_0()
            _ = l_stringValidationUtil
            if (jexc != 0) {
    return 0
    }
            if jt(jm_isNumber_1__hS(l_stringValidationUtil, l_value)) {
                return jgetf_TRUE(BooleanFactory__s_getInstance_0())
            } else {
                for {
                    jm_fireError_1__hS(TextNotificationUtil__s_getInstance_0(), jr_literal(&jls_58b48ff5bf03, "Numbers Only"))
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
                    jm_put_4__hSOSU(TextItemNumberVisitor__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_VISIT(l_commonStrings), l_e)
                    if (jexc != 0) {
    return 0
    }
                }
                if (jexc != 0) {
    return 0
    }
                return jgetf_FALSE(BooleanFactory__s_getInstance_0())
            }
        } else {
            return jgetf_FALSE(BooleanFactory__s_getInstance_0())
        }
    return 0
    return 0
}
var jls_58b48ff5bf03 int64 = 0


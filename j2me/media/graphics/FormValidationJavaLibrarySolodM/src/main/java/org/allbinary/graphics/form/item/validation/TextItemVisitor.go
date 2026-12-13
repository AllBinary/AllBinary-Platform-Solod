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

// jclass TextItemVisitor extends Visitor
var TextItemVisitor__sinit int64 = 0
func TextItemVisitor__clinit() int64 {
    if (TextItemVisitor__sinit != 0) {
        return 0
    }
    TextItemVisitor__sinit = 1
    Visitor__clinit()
    return 0
    return 0
}
func TextItemVisitor__initFields(this int64) int64 {
    return 0
    return 0
}
func TextItemVisitor__init_0(this int64) int64 {
    Visitor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    TextItemVisitor__initFields(this)
    return 0
    return 0
}
func TextItemVisitor__new_0() int64 {
    TextItemVisitor__clinit()
    var this int64 = jnew(jcid_TextItemVisitor, jsize_TextItemVisitor)
    _ = this
    TextItemVisitor__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func TextItemVisitor__m_visit_1__pO(this int64, p_anyType int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
        var l_value int64 = l_anyType
        _ = l_value
        if jt(jb(jm_length_0(l_value) < 2)) {
            return jgetf_TRUE(BooleanFactory__s_getInstance_0())
        } else {
            return jgetf_FALSE(BooleanFactory__s_getInstance_0())
        }
    return 0
    return 0
}


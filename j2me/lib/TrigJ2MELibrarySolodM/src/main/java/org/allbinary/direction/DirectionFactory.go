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
// jpackage org.allbinary.direction

// jclass DirectionFactory extends Object
// jfield DirectionFactory NAME LEFT RIGHT DOWN UP UP_LEFT UP_RIGHT DOWN_LEFT DOWN_RIGHT NOT_BORDERED_WITH NO_DIRECTION TOP BOTTOM ALL_DIRECTION
var DirectionFactory__sinit int64 = 0
var DirectionFactory__sv_instance int64 = 0
func DirectionFactory__sget_instance() int64 {
    DirectionFactory__clinit()
    return DirectionFactory__sv_instance
    return 0
}
func DirectionFactory__sset_instance(v int64) int64 {
    DirectionFactory__clinit()
    DirectionFactory__sv_instance = v
    return v
    return 0
}
func DirectionFactory__clinit() int64 {
    if (DirectionFactory__sinit != 0) {
        return 0
    }
    DirectionFactory__sinit = 1
    Object__clinit()
    DirectionFactory__sv_instance = DirectionFactory__new_0()
    return 0
    return 0
}
func DirectionFactory__initFields(this int64) int64 {
    DirectionFactory__uset_NAME(this, jr_literal(&jls_f2c6cba668ad, "DIRECTION"))
    if (jexc != 0) {
        return 0
    }
    DirectionFactory__uset_LEFT(this, Direction__new_4(jgetf_LEFT(CommonPhoneStrings__s_getInstance_0()), jr_literal(&jls_3eb6074cb628, "WEST"), 0, 1))
    if (jexc != 0) {
        return 0
    }
    DirectionFactory__uset_RIGHT(this, Direction__new_4(jgetf_RIGHT(CommonPhoneStrings__s_getInstance_0()), jr_literal(&jls_c90d334cc2b7, "EAST"), 1, 0))
    if (jexc != 0) {
        return 0
    }
    DirectionFactory__uset_DOWN(this, Direction__new_4(jgetf_DOWN(CommonPhoneStrings__s_getInstance_0()), jr_literal(&jls_ccbf831ccb83, "SOUTH"), 2, 0))
    if (jexc != 0) {
        return 0
    }
    DirectionFactory__uset_UP(this, Direction__new_4(jgetf_UP(CommonPhoneStrings__s_getInstance_0()), jr_literal(&jls_7e85db9a49c6, "NORTH"), 3, 0))
    if (jexc != 0) {
        return 0
    }
    DirectionFactory__uset_NOT_BORDERED_WITH(this, Direction__new_4(jr_literal(&jls_732b4fc27ee5, "NOT_BORDERED_WITH"), jr_literal(&jls_732b4fc27ee5, "NOT_BORDERED_WITH"), 8, 0))
    if (jexc != 0) {
        return 0
    }
    DirectionFactory__uset_NO_DIRECTION(this, Direction__new_4(jr_literal(&jls_5ae4f50fc5b1, "NO_DIRECTION"), jr_literal(&jls_5ae4f50fc5b1, "NO_DIRECTION"), 9, 0))
    if (jexc != 0) {
        return 0
    }
    DirectionFactory__uset_TOP(this, Direction__new_4(jr_literal(&jls_5d37ec2ba7e3, "TOP"), jr_literal(&jls_5d37ec2ba7e3, "TOP"), 10, 0))
    if (jexc != 0) {
        return 0
    }
    DirectionFactory__uset_BOTTOM(this, Direction__new_4(jr_literal(&jls_ad9bec905897, "BOTTOM"), jr_literal(&jls_ad9bec905897, "BOTTOM"), 11, 0))
    if (jexc != 0) {
        return 0
    }
    DirectionFactory__uset_ALL_DIRECTION(this, Direction__new_4(jr_literal(&jls_a1f3168226ae, "ALL_DIRECTION"), jr_literal(&jls_a1f3168226ae, "ALL_DIRECTION"), 12, 0))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func DirectionFactory__s_getInstance_0() int64 {
    DirectionFactory__clinit()
        return DirectionFactory__sget_instance()
    return 0
    return 0
}
func DirectionFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    DirectionFactory__initFields(this)
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        var l_commonSeps int64 = CommonSeps__s_getInstance_0()
        _ = l_commonSeps
        if (jexc != 0) {
    return 0
    }
        DirectionFactory__uset_UP_LEFT(this, Direction__new_4(jr_literal(&jls_d381e588e3ca, "UP LEFT"), jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(l_stringBuffer, jm_getOtherName_0(DirectionFactory__uget_UP(this))), jgetf_SPACE(l_commonSeps)), jm_getOtherName_0(DirectionFactory__uget_LEFT(this)))), 4, 0))
        if (jexc != 0) {
    return 0
    }
        jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
        if (jexc != 0) {
    return 0
    }
        DirectionFactory__uset_UP_RIGHT(this, Direction__new_4(jr_literal(&jls_2ff3e2e592ae, "UP RIGHT"), jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(l_stringBuffer, jm_getOtherName_0(DirectionFactory__uget_UP(this))), jgetf_SPACE(l_commonSeps)), jm_getOtherName_0(DirectionFactory__uget_RIGHT(this)))), 5, 0))
        if (jexc != 0) {
    return 0
    }
        jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
        if (jexc != 0) {
    return 0
    }
        DirectionFactory__uset_DOWN_LEFT(this, Direction__new_4(jr_literal(&jls_412aca7afb94, "DOWN LEFT"), jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(l_stringBuffer, jm_getOtherName_0(DirectionFactory__uget_DOWN(this))), jgetf_SPACE(l_commonSeps)), jm_getOtherName_0(DirectionFactory__uget_LEFT(this)))), 6, 0))
        if (jexc != 0) {
    return 0
    }
        jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
        if (jexc != 0) {
    return 0
    }
        DirectionFactory__uset_DOWN_RIGHT(this, Direction__new_4(jr_literal(&jls_db23d45bd009, "DOWN RIGHT"), jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(l_stringBuffer, jm_getOtherName_0(DirectionFactory__uget_DOWN(this))), jgetf_SPACE(l_commonSeps)), jm_getOtherName_0(DirectionFactory__uget_RIGHT(this)))), 7, 0))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func DirectionFactory__new_0() int64 {
    DirectionFactory__clinit()
    var this int64 = jnew(jcid_DirectionFactory, jsize_DirectionFactory)
    _ = this
    DirectionFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
var jls_f2c6cba668ad int64 = 0
var jls_3eb6074cb628 int64 = 0
var jls_c90d334cc2b7 int64 = 0
var jls_ccbf831ccb83 int64 = 0
var jls_7e85db9a49c6 int64 = 0
var jls_732b4fc27ee5 int64 = 0
var jls_5ae4f50fc5b1 int64 = 0
var jls_5d37ec2ba7e3 int64 = 0
var jls_ad9bec905897 int64 = 0
var jls_a1f3168226ae int64 = 0
var jls_d381e588e3ca int64 = 0
var jls_2ff3e2e592ae int64 = 0
var jls_412aca7afb94 int64 = 0
var jls_db23d45bd009 int64 = 0


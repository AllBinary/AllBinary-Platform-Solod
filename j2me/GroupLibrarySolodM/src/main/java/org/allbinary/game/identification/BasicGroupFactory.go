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
// jpackage org.allbinary.game.identification

// jclass BasicGroupFactory extends Object
// jfield BasicGroupFactory NAME NO_SUCH_GROUP GOOD ENEMY ENEMY_ON_LEVEL NONE GOOD_ARRAY ENEMY_ARRAY ENEMY_ON_LEVEL_ARRAY NONE_ARRAY
var BasicGroupFactory__sinit int64 = 0
var BasicGroupFactory__sv_instance int64 = 0
func BasicGroupFactory__sget_instance() int64 {
    BasicGroupFactory__clinit()
    return BasicGroupFactory__sv_instance
    return 0
}
func BasicGroupFactory__sset_instance(v int64) int64 {
    BasicGroupFactory__clinit()
    BasicGroupFactory__sv_instance = v
    return v
    return 0
}
func BasicGroupFactory__clinit() int64 {
    if (BasicGroupFactory__sinit != 0) {
        return 0
    }
    BasicGroupFactory__sinit = 1
    Object__clinit()
    BasicGroupFactory__sv_instance = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    return 0
    return 0
}
func BasicGroupFactory__initFields(this int64) int64 {
    BasicGroupFactory__uset_NAME(this, jr_literal(&jls_a9be6e5941d6, "GROUP_NAME"))
    if (jexc != 0) {
        return 0
    }
    BasicGroupFactory__uset_NO_SUCH_GROUP(this, jr_literal(&jls_a7cbeb5617e8, "No Such Group: "))
    if (jexc != 0) {
        return 0
    }
    BasicGroupFactory__uset_GOOD(this, Group__new_2(jr_literal(&jls_a647c0850060, "Good Guys"), jr_i16(0)))
    if (jexc != 0) {
        return 0
    }
    BasicGroupFactory__uset_ENEMY(this, Group__new_2(jr_literal(&jls_60a86b5c2315, "Bad Guys"), jr_i16(1)))
    if (jexc != 0) {
        return 0
    }
    BasicGroupFactory__uset_ENEMY_ON_LEVEL(this, Group__new_2(jr_literal(&jls_2f418c718453, "Bad Guys on Level"), jr_i16(2)))
    if (jexc != 0) {
        return 0
    }
    BasicGroupFactory__uset_NONE(this, Group__new_2(jr_literal(&jls_998e687ee36c, "Not On A Team"), jr_i16(3)))
    if (jexc != 0) {
        return 0
    }
    BasicGroupFactory__uset_GOOD_ARRAY(this, jr_aput(jr_newArray(1), 0, BasicGroupFactory__uget_GOOD(this)))
    if (jexc != 0) {
        return 0
    }
    BasicGroupFactory__uset_ENEMY_ARRAY(this, jr_aput(jr_newArray(1), 0, BasicGroupFactory__uget_ENEMY(this)))
    if (jexc != 0) {
        return 0
    }
    BasicGroupFactory__uset_ENEMY_ON_LEVEL_ARRAY(this, jr_aput(jr_aput(jr_newArray(2), 0, BasicGroupFactory__uget_ENEMY(this)), 1, BasicGroupFactory__uget_ENEMY_ON_LEVEL(this)))
    if (jexc != 0) {
        return 0
    }
    BasicGroupFactory__uset_NONE_ARRAY(this, jr_aput(jr_newArray(1), 0, BasicGroupFactory__uget_NONE(this)))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BasicGroupFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return BasicGroupFactory__initFields(this)
    return 0
}
func BasicGroupFactory__new_0() int64 {
    BasicGroupFactory__clinit()
    var this int64 = jnew(jcid_BasicGroupFactory, jsize_BasicGroupFactory)
    _ = this
    BasicGroupFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicGroupFactory__s_getInstance_0() int64 {
    BasicGroupFactory__clinit()
        if jt(jb(BasicGroupFactory__sget_instance() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))) {
            BasicGroupFactory__sset_instance(BasicGroupFactory__new_0())
            if (jexc != 0) {
    return 0
    }
        }
        return BasicGroupFactory__sget_instance()
    return 0
    return 0
}
var jls_a9be6e5941d6 int64 = 0
var jls_a7cbeb5617e8 int64 = 0
var jls_a647c0850060 int64 = 0
var jls_60a86b5c2315 int64 = 0
var jls_2f418c718453 int64 = 0
var jls_998e687ee36c int64 = 0


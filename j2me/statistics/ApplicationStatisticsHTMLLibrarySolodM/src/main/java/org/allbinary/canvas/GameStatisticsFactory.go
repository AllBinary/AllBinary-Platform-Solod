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
// jpackage org.allbinary.canvas

// jclass GameStatisticsFactory extends BaseGameStatistics
// jfield GameStatisticsFactory stringBuffer
var GameStatisticsFactory__sinit int64 = 0
var GameStatisticsFactory__sv_instance int64 = 0
func GameStatisticsFactory__sget_instance() int64 {
    GameStatisticsFactory__clinit()
    return GameStatisticsFactory__sv_instance
    return 0
}
func GameStatisticsFactory__sset_instance(v int64) int64 {
    GameStatisticsFactory__clinit()
    GameStatisticsFactory__sv_instance = v
    return v
    return 0
}
func GameStatisticsFactory__clinit() int64 {
    if (GameStatisticsFactory__sinit != 0) {
        return 0
    }
    GameStatisticsFactory__sinit = 1
    BaseGameStatistics__clinit()
    GameStatisticsFactory__sv_instance = GameStatisticsFactory__new_0()
    return 0
    return 0
}
func GameStatisticsFactory__initFields(this int64) int64 {
    GameStatisticsFactory__uset_stringBuffer(this, StringMaker__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GameStatisticsFactory__init_0(this int64) int64 {
    BaseGameStatistics__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return GameStatisticsFactory__initFields(this)
    return 0
}
func GameStatisticsFactory__new_0() int64 {
    GameStatisticsFactory__clinit()
    var this int64 = jnew(jcid_GameStatisticsFactory, jsize_GameStatisticsFactory)
    _ = this
    GameStatisticsFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameStatisticsFactory__s_getInstance_0() int64 {
    GameStatisticsFactory__clinit()
        return GameStatisticsFactory__sget_instance()
    return 0
    return 0
}
func GameStatisticsFactory__m_add_1__pS(this int64, p_string int64) int64 {
    var l_string int64 = p_string
    _ = l_string
        if jt(jb(jm_length_0(GameStatisticsFactory__uget_stringBuffer(this)) > 12000)) {
            jm_delete_2__hII(GameStatisticsFactory__uget_stringBuffer(this), 0, jm_length_0(GameStatisticsFactory__uget_stringBuffer(this)))
            if (jexc != 0) {
    return 0
    }
            jm_append_1__hS(GameStatisticsFactory__uget_stringBuffer(this), jr_literal(&jls_a39b38e2a150, "Old Stats Cleared"))
            if (jexc != 0) {
    return 0
    }
        }
        jm_append_1__hS(GameStatisticsFactory__uget_stringBuffer(this), l_string)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameStatisticsFactory__m_toString_0(this int64) int64 {
        return jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), BaseGameStatistics__m_toString_0(this)), jm_toString_0(GameStatisticsFactory__uget_stringBuffer(this))))
    return 0
    return 0
}
var jls_a39b38e2a150 int64 = 0


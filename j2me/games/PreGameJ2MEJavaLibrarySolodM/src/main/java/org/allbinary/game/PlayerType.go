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
// jpackage org.allbinary.game

// jclass PlayerType extends Object
// jfield PlayerType id name
var PlayerType__sinit int64 = 0
func PlayerType__clinit() int64 {
    if (PlayerType__sinit != 0) {
        return 0
    }
    PlayerType__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func PlayerType__initFields(this int64) int64 {
    PlayerType__uset_name(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func PlayerType__init_2(this int64, p_name int64, p_value int64) int64 {
    var l_name int64 = p_name
    _ = l_name
    var l_value int64 = p_value
    _ = l_value
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    PlayerType__initFields(this)
        PlayerType__uset_name(this, l_name)
        PlayerType__uset_id(this, l_value)
    return 0
    return 0
}
func PlayerType__new_2(p_name int64, p_value int64) int64 {
    PlayerType__clinit()
    var this int64 = jnew(jcid_PlayerType, jsize_PlayerType)
    _ = this
    PlayerType__init_2(this, p_name, p_value)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PlayerType__m_getId_0(this int64) int64 {
        return PlayerType__uget_id(this)
    return 0
    return 0
}
func PlayerType__m_getName_0(this int64) int64 {
        return PlayerType__uget_name(this)
    return 0
    return 0
}
func PlayerType__m_toString_0(this int64) int64 {
        return jm_getName_0(this)
    return 0
    return 0
}


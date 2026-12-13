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
// jpackage org.allbinary.game.input.event

// jclass GameKeyEvent extends AllBinaryEventObject
// jfield GameKeyEvent sourceId repeated key gameActionKey originalKey
var GameKeyEvent__sinit int64 = 0
var GameKeyEvent__sv_NONE int64 = 0
func GameKeyEvent__sget_NONE() int64 {
    GameKeyEvent__clinit()
    return GameKeyEvent__sv_NONE
    return 0
}
func GameKeyEvent__sset_NONE(v int64) int64 {
    GameKeyEvent__clinit()
    GameKeyEvent__sv_NONE = v
    return v
    return 0
}
func GameKeyEvent__clinit() int64 {
    if (GameKeyEvent__sinit != 0) {
        return 0
    }
    GameKeyEvent__sinit = 1
    AllBinaryEventObject__clinit()
    GameKeyEvent__sv_NONE = GameKeyEvent__new_6(jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()), (-1), (-1), (-1), (-1), 0)
    return 0
    return 0
}
func GameKeyEvent__initFields(this int64) int64 {
    return 0
    return 0
}
func GameKeyEvent__s_createEvent_3__pOII(p_anyType int64, p_sourceId int64, p_key int64) int64 {
    GameKeyEvent__clinit()
    var l_anyType int64 = p_anyType
    _ = l_anyType
    var l_sourceId int64 = p_sourceId
    _ = l_sourceId
    var l_key int64 = p_key
    _ = l_key
        return GameKeyEvent__new_6(l_anyType, l_sourceId, 0, 0, l_key, 0)
    return 0
    return 0
}
func GameKeyEvent__init_6(this int64, p_anyType int64, p_sourceId int64, p_originalKey int64, p_gameActionKey int64, p_key int64, p_repeated int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
    var l_sourceId int64 = p_sourceId
    _ = l_sourceId
    var l_originalKey int64 = p_originalKey
    _ = l_originalKey
    var l_gameActionKey int64 = p_gameActionKey
    _ = l_gameActionKey
    var l_key int64 = p_key
    _ = l_key
    var l_repeated int64 = p_repeated
    _ = l_repeated
        AllBinaryEventObject__init_1(this, l_anyType)
        if (jexc != 0) {
    return 0
    }
        GameKeyEvent__initFields(this)
        GameKeyEvent__uset_sourceId(this, l_sourceId)
        jm_setOriginalKey_1__hI(this, l_originalKey)
        if (jexc != 0) {
    return 0
    }
        GameKeyEvent__uset_key(this, l_key)
        jm_setGameActionKey_1__hI(this, l_gameActionKey)
        if (jexc != 0) {
    return 0
    }
        jm_setRepeatEvents_1__hZ(this, l_repeated)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameKeyEvent__new_6(p_anyType int64, p_sourceId int64, p_originalKey int64, p_gameActionKey int64, p_key int64, p_repeated int64) int64 {
    GameKeyEvent__clinit()
    var this int64 = jnew(jcid_GameKeyEvent, jsize_GameKeyEvent)
    _ = this
    GameKeyEvent__init_6(this, p_anyType, p_sourceId, p_originalKey, p_gameActionKey, p_key, p_repeated)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameKeyEvent__m_init_1__pO(this int64, p_anyType int64) int64 {
    var l_anyType int64 = p_anyType
    _ = l_anyType
        jm_setSource_1__hO__xAny(this, l_anyType)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameKeyEvent__m_setRepeatEvents_1__pZ(this int64, p_repeated int64) int64 {
    var l_repeated int64 = p_repeated
    _ = l_repeated
        GameKeyEvent__uset_repeated(this, l_repeated)
    return 0
    return 0
}
func GameKeyEvent__m_hasRepeatEvents_0(this int64) int64 {
        return GameKeyEvent__uget_repeated(this)
    return 0
    return 0
}
func GameKeyEvent__m_getKey_0(this int64) int64 {
        return GameKeyEvent__uget_key(this)
    return 0
    return 0
}
func GameKeyEvent__m_toString_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_c77feb4e9387, "\x0aKey: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_getKey_0(this))
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
func GameKeyEvent__m_getOriginalKey_0(this int64) int64 {
        return GameKeyEvent__uget_originalKey(this)
    return 0
    return 0
}
func GameKeyEvent__m_setOriginalKey_1__pI(this int64, p_originalKey int64) int64 {
    var l_originalKey int64 = p_originalKey
    _ = l_originalKey
        GameKeyEvent__uset_originalKey(this, l_originalKey)
    return 0
    return 0
}
func GameKeyEvent__m_getGameActionKey_0(this int64) int64 {
        return GameKeyEvent__uget_gameActionKey(this)
    return 0
    return 0
}
func GameKeyEvent__m_setGameActionKey_1__pI(this int64, p_gameActionKey int64) int64 {
    var l_gameActionKey int64 = p_gameActionKey
    _ = l_gameActionKey
        GameKeyEvent__uset_gameActionKey(this, l_gameActionKey)
    return 0
    return 0
}
func GameKeyEvent__m_getSourceId_0(this int64) int64 {
        return GameKeyEvent__uget_sourceId(this)
    return 0
    return 0
}
var jls_c77feb4e9387 int64 = 0


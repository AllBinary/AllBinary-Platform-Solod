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
// jpackage org.allbinary.game.input

// jclass GameKeyUtil extends Object
var GameKeyUtil__sinit int64 = 0
var GameKeyUtil__sv_instance int64 = 0
func GameKeyUtil__sget_instance() int64 {
    GameKeyUtil__clinit()
    return GameKeyUtil__sv_instance
    return 0
}
func GameKeyUtil__sset_instance(v int64) int64 {
    GameKeyUtil__clinit()
    GameKeyUtil__sv_instance = v
    return v
    return 0
}
func GameKeyUtil__clinit() int64 {
    if (GameKeyUtil__sinit != 0) {
        return 0
    }
    GameKeyUtil__sinit = 1
    Object__clinit()
    GameKeyUtil__sv_instance = GameKeyUtil__new_0()
    return 0
    return 0
}
func GameKeyUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func GameKeyUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return GameKeyUtil__initFields(this)
    return 0
}
func GameKeyUtil__new_0() int64 {
    GameKeyUtil__clinit()
    var this int64 = jnew(jcid_GameKeyUtil, jsize_GameKeyUtil)
    _ = this
    GameKeyUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameKeyUtil__m_isDirectionKey_1__pI(this int64, p_key int64) int64 {
    var l_key int64 = p_key
    _ = l_key
        if jt(jb(jt(jb(jt(jb(jt(jb(l_key == Canvas__sget_UP())) || jt(jb(l_key == Canvas__sget_DOWN())))) || jt(jb(l_key == Canvas__sget_LEFT())))) || jt(jb(l_key == Canvas__sget_RIGHT())))) {
            return 1
        } else {
            return 0
        }
    return 0
    return 0
}
func GameKeyUtil__s_getInstance_0() int64 {
    GameKeyUtil__clinit()
        return GameKeyUtil__sget_instance()
    return 0
    return 0
}


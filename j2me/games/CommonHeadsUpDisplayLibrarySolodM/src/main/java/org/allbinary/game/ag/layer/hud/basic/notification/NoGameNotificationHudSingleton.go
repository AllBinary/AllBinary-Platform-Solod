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
// jpackage org.allbinary.game.ag.layer.hud.basic.notification

// jclass NoGameNotificationHudSingleton extends Object
// jfield NoGameNotificationHudSingleton logUtil gameNotificationHud
var NoGameNotificationHudSingleton__sinit int64 = 0
var NoGameNotificationHudSingleton__sv_instance int64 = 0
func NoGameNotificationHudSingleton__sget_instance() int64 {
    NoGameNotificationHudSingleton__clinit()
    return NoGameNotificationHudSingleton__sv_instance
    return 0
}
func NoGameNotificationHudSingleton__sset_instance(v int64) int64 {
    NoGameNotificationHudSingleton__clinit()
    NoGameNotificationHudSingleton__sv_instance = v
    return v
    return 0
}
func NoGameNotificationHudSingleton__clinit() int64 {
    if (NoGameNotificationHudSingleton__sinit != 0) {
        return 0
    }
    NoGameNotificationHudSingleton__sinit = 1
    Object__clinit()
    NoGameNotificationHudSingleton__sv_instance = NoGameNotificationHudSingleton__new_0()
    return 0
    return 0
}
func NoGameNotificationHudSingleton__initFields(this int64) int64 {
    NoGameNotificationHudSingleton__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    NoGameNotificationHudSingleton__uset_gameNotificationHud(this, GameNotificationHud__sget_NULL_GAME_NOTIFICATION())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func NoGameNotificationHudSingleton__s_getInstance_0() int64 {
    NoGameNotificationHudSingleton__clinit()
        return NoGameNotificationHudSingleton__sget_instance()
    return 0
    return 0
}
func NoGameNotificationHudSingleton__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    NoGameNotificationHudSingleton__initFields(this)
        for {
            var l_basicHudFactory int64 = BasicHudFactory__s_getInstance_0()
            _ = l_basicHudFactory
            if (jexc != 0) {
    break
    }
            NoGameNotificationHudSingleton__uset_gameNotificationHud(this, NoGameGameNotificationHud__new_0())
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
            jm_put_4__hSOSU(NoGameNotificationHudSingleton__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_CONSTRUCTOR(l_commonStrings), l_e)
            if (jexc != 0) {
    return 0
    }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func NoGameNotificationHudSingleton__new_0() int64 {
    NoGameNotificationHudSingleton__clinit()
    var this int64 = jnew(jcid_NoGameNotificationHudSingleton, jsize_NoGameNotificationHudSingleton)
    _ = this
    NoGameNotificationHudSingleton__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func NoGameNotificationHudSingleton__m_getGameNotificationHud_0(this int64) int64 {
        return NoGameNotificationHudSingleton__uget_gameNotificationHud(this)
    return 0
    return 0
}


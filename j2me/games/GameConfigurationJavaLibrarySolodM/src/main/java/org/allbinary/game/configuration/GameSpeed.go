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
// jpackage org.allbinary.game.configuration

// jclass GameSpeed extends Object
var GameSpeed__sinit int64 = 0
var GameSpeed__sv_instance int64 = 0
func GameSpeed__sget_instance() int64 {
    GameSpeed__clinit()
    return GameSpeed__sv_instance
    return 0
}
func GameSpeed__sset_instance(v int64) int64 {
    GameSpeed__clinit()
    GameSpeed__sv_instance = v
    return v
    return 0
}
func GameSpeed__clinit() int64 {
    if (GameSpeed__sinit != 0) {
        return 0
    }
    GameSpeed__sinit = 1
    Object__clinit()
    GameSpeed__sv_instance = GameSpeed__new_0()
    return 0
    return 0
}
func GameSpeed__initFields(this int64) int64 {
    return 0
    return 0
}
func GameSpeed__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return GameSpeed__initFields(this)
    return 0
}
func GameSpeed__new_0() int64 {
    GameSpeed__clinit()
    var this int64 = jnew(jcid_GameSpeed, jsize_GameSpeed)
    _ = this
    GameSpeed__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameSpeed__m_getSpeed_0(this int64) int64 {
        var l_speedGameConfiguration int64 = jgetf_SPEED(GameConfigurationCentral__s_getInstance_0())
        _ = l_speedGameConfiguration
        if (jexc != 0) {
    return 0
    }
        return (ji(ji(jm_intValue_0(jm_getMaxValue_0(l_speedGameConfiguration)) - jm_intValue_0(jm_getValue_0(l_speedGameConfiguration))) + 1))
    return 0
    return 0
}
func GameSpeed__m_getDelay_0(this int64) int64 {
        var l_speedGameConfiguration int64 = jgetf_SPEED(GameConfigurationCentral__s_getInstance_0())
        _ = l_speedGameConfiguration
        if (jexc != 0) {
    return 0
    }
        return ji(19 * (ji(jm_intValue_0(jm_getMaxValue_0(l_speedGameConfiguration)) - jm_intValue_0(jm_getValue_0(l_speedGameConfiguration)))))
    return 0
    return 0
}
func GameSpeed__s_getInstance_0() int64 {
    GameSpeed__clinit()
        return GameSpeed__sget_instance()
    return 0
    return 0
}


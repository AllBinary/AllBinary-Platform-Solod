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

// jclass GameConfigurationUtil extends Object
// jfield GameConfigurationUtil logUtil commonStrings GAUGE_UPDATE FROM TO COMPETITION_VALUE
var GameConfigurationUtil__sinit int64 = 0
var GameConfigurationUtil__sv_instance int64 = 0
func GameConfigurationUtil__sget_instance() int64 {
    GameConfigurationUtil__clinit()
    return GameConfigurationUtil__sv_instance
    return 0
}
func GameConfigurationUtil__sset_instance(v int64) int64 {
    GameConfigurationUtil__clinit()
    GameConfigurationUtil__sv_instance = v
    return v
    return 0
}
func GameConfigurationUtil__clinit() int64 {
    if (GameConfigurationUtil__sinit != 0) {
        return 0
    }
    GameConfigurationUtil__sinit = 1
    Object__clinit()
    GameConfigurationUtil__sv_instance = GameConfigurationUtil__new_0()
    return 0
    return 0
}
func GameConfigurationUtil__initFields(this int64) int64 {
    GameConfigurationUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    GameConfigurationUtil__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    GameConfigurationUtil__uset_GAUGE_UPDATE(this, jr_literal(&jls_b7e3804728f4, "Gauge Update: "))
    if (jexc != 0) {
        return 0
    }
    GameConfigurationUtil__uset_FROM(this, jr_literal(&jls_c88ac1a45adc, " from: "))
    if (jexc != 0) {
        return 0
    }
    GameConfigurationUtil__uset_TO(this, jr_literal(&jls_61b738b17322, " to: "))
    if (jexc != 0) {
        return 0
    }
    GameConfigurationUtil__uset_COMPETITION_VALUE(this, 1)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GameConfigurationUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return GameConfigurationUtil__initFields(this)
    return 0
}
func GameConfigurationUtil__new_0() int64 {
    GameConfigurationUtil__clinit()
    var this int64 = jnew(jcid_GameConfigurationUtil, jsize_GameConfigurationUtil)
    _ = this
    GameConfigurationUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameConfigurationUtil__s_getInstance_0() int64 {
    GameConfigurationUtil__clinit()
        return GameConfigurationUtil__sget_instance()
    return 0
    return 0
}
func GameConfigurationUtil__m_change_2__pOO(this int64, p_gameOptionsForm int64, p_gauge int64) int64 {
    var l_gameOptionsForm int64 = p_gameOptionsForm
    _ = l_gameOptionsForm
    var l_gauge int64 = p_gauge
    _ = l_gauge
        jm_update_1__hO__xGameConfigurationGauge(this, l_gauge)
        if (jexc != 0) {
    return 0
    }
        var l_gameConfigurationSingleton int64 = GameConfigurationSingleton__s_getInstance_0()
        _ = l_gameConfigurationSingleton
        if (jexc != 0) {
    return 0
    }
        var l_gameConfiguration int64 = jm_getInstanceByName_1__hS(l_gameConfigurationSingleton, jm_getLabel_0(l_gauge))
        _ = l_gameConfiguration
        if (jexc != 0) {
    return 0
    }
        jm_updateChallange_2__hOO__xGameOptionsForm_GameConfiguration(this, l_gameOptionsForm, l_gameConfiguration)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameConfigurationUtil__m_update_1__pO(this int64, p_gauge int64) int64 {
    var l_gauge int64 = p_gauge
    _ = l_gauge
        var l_gameConfigurationSingleton int64 = GameConfigurationSingleton__s_getInstance_0()
        _ = l_gameConfigurationSingleton
        if (jexc != 0) {
    return 0
    }
        var l_gameConfiguration int64 = jm_getInstanceByName_1__hS(l_gameConfigurationSingleton, jm_getLabel_0(l_gauge))
        _ = l_gameConfiguration
        if (jexc != 0) {
    return 0
    }
        var l_smallIntegerSingletonFactory int64 = SmallIntegerSingletonFactory__s_getInstance_0()
        _ = l_smallIntegerSingletonFactory
        if (jexc != 0) {
    return 0
    }
        var l_value int64 = jm_getAt_1__hU(l_smallIntegerSingletonFactory, ji(jm_getValue_0(l_gauge) + jm_intValue_0(jm_getMinValue_0(l_gameConfiguration))))
        _ = l_value
        if (jexc != 0) {
    return 0
    }
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, GameConfigurationUtil__uget_GAUGE_UPDATE(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(l_gameConfiguration))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, GameConfigurationUtil__uget_FROM(this))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_intValue_0(jm_getValue_0(l_gameConfiguration)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, GameConfigurationUtil__uget_TO(this))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_intValue_0(l_value))
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(GameConfigurationUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_UPDATE(GameConfigurationUtil__uget_commonStrings(this)))
        if (jexc != 0) {
    return 0
    }
        jm_setValue_1__hO__xInteger(l_gameConfiguration, l_value)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameConfigurationUtil__m_setDefault_1__pO(this int64, p_gauge int64) int64 {
    var l_gauge int64 = p_gauge
    _ = l_gauge
        var l_gameConfigurationSingleton int64 = GameConfigurationSingleton__s_getInstance_0()
        _ = l_gameConfigurationSingleton
        if (jexc != 0) {
    return 0
    }
        var l_gameConfiguration int64 = jm_getInstanceByName_1__hS(l_gameConfigurationSingleton, jm_getLabel_0(l_gauge))
        _ = l_gameConfiguration
        if (jexc != 0) {
    return 0
    }
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_0f8d87572f74, "Gauge Default: "))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(l_gameConfiguration))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, GameConfigurationUtil__uget_TO(this))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_intValue_0(jm_getDefaultValue_0(l_gameConfiguration)))
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(GameConfigurationUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_c69910f8b8f6, "setDefault"))
        if (jexc != 0) {
    return 0
    }
        jm_setValue_1__hI(l_gauge, ji(jm_intValue_0(jm_getDefaultValue_0(l_gameConfiguration)) - jm_intValue_0(jm_getMinValue_0(l_gameConfiguration))))
        if (jexc != 0) {
    return 0
    }
        jm_setValue_1__hU(l_gameConfiguration, jm_getDefaultValue_0(l_gameConfiguration))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameConfigurationUtil__m_updateChallange_2__pOO(this int64, p_gameOptionsForm int64, p_gameConfiguration int64) int64 {
    var l_gameOptionsForm int64 = p_gameOptionsForm
    _ = l_gameOptionsForm
    var l_gameConfiguration int64 = p_gameConfiguration
    _ = l_gameConfiguration
        var l_gameConfigurationSingleton int64 = GameConfigurationSingleton__s_getInstance_0()
        _ = l_gameConfigurationSingleton
        if (jexc != 0) {
    return 0
    }
        var l_gameConfigurationCentral int64 = GameConfigurationCentral__s_getInstance_0()
        _ = l_gameConfigurationCentral
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_gameConfiguration == jgetf_CHALLENGE_LEVEL(l_gameConfigurationCentral))) {
            jm_putF_3__hSOS(GameConfigurationUtil__uget_logUtil(this), jgetf_START(GameConfigurationUtil__uget_commonStrings(this)), this, jr_literal(&jls_b0f53bb3b753, "updateChallange"))
            if (jexc != 0) {
    return 0
    }
            jm_setValue_1__hU(jgetf_COLLIDE_DAMAGE(l_gameConfigurationCentral), jm_getValue_0(l_gameConfiguration))
            if (jexc != 0) {
    return 0
    }
            jm_setValue_1__hU(jgetf_ATTACK_CHALLENGE_LEVEL(l_gameConfigurationCentral), jm_getValue_0(l_gameConfiguration))
            if (jexc != 0) {
    return 0
    }
            jm_setValue_1__hU(jgetf_DURABILITY_CHALLENGE_LEVEL(l_gameConfigurationCentral), jm_getValue_0(l_gameConfiguration))
            if (jexc != 0) {
    return 0
    }
            jm_setValue_1__hU(jgetf_SPEED_CHALLENGE_LEVEL(l_gameConfigurationCentral), jm_getValue_0(l_gameConfiguration))
            if (jexc != 0) {
    return 0
    }
            var l_size int64 = jm_size_0(l_gameOptionsForm)
            _ = l_size
            if (jexc != 0) {
    return 0
    }
            {
                var l_index int64 = 0
            _ = l_index
                var jfirst_N81035 bool = true
_ = jfirst_N81035
                for {
                    if (!jfirst_N81035) {
                        l_index = ji(l_index + 1)
                    }
                    jfirst_N81035 = false
                    if (!jt(jb(l_index < l_size))) {
                        break
                    }
                var l_item int64 = jm_get_1__hI(l_gameOptionsForm, l_index)
                _ = l_item
                if (jexc != 0) {
    break
    }
                if jt(jb(jisa(jclass(l_item), jcid_GameConfigurationGauge))) {
                    var l_gauge int64 = l_item
                    _ = l_gauge
                    var l_name int64 = jm_getLabel_0(l_item)
                    _ = l_name
                    if (jexc != 0) {
    break
    }
                    var l_nextGameConfiguration int64 = jm_getInstanceByName_1__hS(l_gameConfigurationSingleton, l_name)
                    _ = l_nextGameConfiguration
                    if (jexc != 0) {
    break
    }
                    if jt(jb(l_nextGameConfiguration == jgetf_COLLIDE_DAMAGE(l_gameConfigurationCentral))) {
                        jm_setValue_1__hI(l_gauge, ji(jm_intValue_0(jm_getValue_0(jgetf_COLLIDE_DAMAGE(l_gameConfigurationCentral))) - jm_intValue_0(jm_getMinValue_0(l_gameConfiguration))))
                        if (jexc != 0) {
    break
    }
                    } else if jt(jb(l_nextGameConfiguration == jgetf_DURABILITY_CHALLENGE_LEVEL(l_gameConfigurationCentral))) {
                        jm_setValue_1__hI(l_gauge, ji(jm_intValue_0(jm_getValue_0(jgetf_DURABILITY_CHALLENGE_LEVEL(l_gameConfigurationCentral))) - jm_intValue_0(jm_getMinValue_0(l_gameConfiguration))))
                        if (jexc != 0) {
    break
    }
                    } else if jt(jb(l_nextGameConfiguration == jgetf_ATTACK_CHALLENGE_LEVEL(l_gameConfigurationCentral))) {
                        jm_setValue_1__hI(l_gauge, ji(jm_intValue_0(jm_getValue_0(jgetf_ATTACK_CHALLENGE_LEVEL(l_gameConfigurationCentral))) - jm_intValue_0(jm_getMinValue_0(l_gameConfiguration))))
                        if (jexc != 0) {
    break
    }
                    } else if jt(jb(l_nextGameConfiguration == jgetf_SPEED_CHALLENGE_LEVEL(l_gameConfigurationCentral))) {
                        jm_setValue_1__hI(l_gauge, ji(jm_intValue_0(jm_getValue_0(jgetf_SPEED_CHALLENGE_LEVEL(l_gameConfigurationCentral))) - jm_intValue_0(jm_getMinValue_0(l_gameConfiguration))))
                        if (jexc != 0) {
    break
    }
                    }
                }
                }
            }
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func GameConfigurationUtil__m_updateCompetitionValue_0(this int64) int64 {
        jm_putF_3__hSOS(GameConfigurationUtil__uget_logUtil(this), jgetf_START(GameConfigurationUtil__uget_commonStrings(this)), this, jr_literal(&jls_6ce4ff2cfc35, "updateCompetitionValue"))
        if (jexc != 0) {
    return 0
    }
        var l_gameConfigurationCentral int64 = GameConfigurationCentral__s_getInstance_0()
        _ = l_gameConfigurationCentral
        if (jexc != 0) {
    return 0
    }
        GameConfigurationUtil__uset_COMPETITION_VALUE(this, ji(ji(ji(jm_intValue_0(jm_getValue_0(jgetf_COLLIDE_DAMAGE(l_gameConfigurationCentral))) + jm_intValue_0(jm_getValue_0(jgetf_ATTACK_CHALLENGE_LEVEL(l_gameConfigurationCentral)))) + jm_intValue_0(jm_getValue_0(jgetf_DURABILITY_CHALLENGE_LEVEL(l_gameConfigurationCentral)))) + jm_intValue_0(jm_getValue_0(jgetf_SPEED_CHALLENGE_LEVEL(l_gameConfigurationCentral)))))
        if (jexc != 0) {
    return 0
    }
        GameConfigurationUtil__uset_COMPETITION_VALUE(this, (jishr(GameConfigurationUtil__uget_COMPETITION_VALUE(this), 2)))
    return 0
    return 0
}
func GameConfigurationUtil__m_getCompetitionValue_0(this int64) int64 {
        return GameConfigurationUtil__uget_COMPETITION_VALUE(this)
    return 0
    return 0
}
var jls_b7e3804728f4 int64 = 0
var jls_c88ac1a45adc int64 = 0
var jls_61b738b17322 int64 = 0
var jls_0f8d87572f74 int64 = 0
var jls_c69910f8b8f6 int64 = 0
var jls_b0f53bb3b753 int64 = 0
var jls_6ce4ff2cfc35 int64 = 0


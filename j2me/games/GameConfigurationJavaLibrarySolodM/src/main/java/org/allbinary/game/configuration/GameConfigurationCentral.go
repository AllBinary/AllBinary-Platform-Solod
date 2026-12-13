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

// jclass GameConfigurationCentral extends Object
// jfield GameConfigurationCentral logUtil SCALE ORIENTATION SENSOR_UPDATE_RATE VIBRATION CHALLENGE_LEVEL COLLIDE_DAMAGE DURABILITY_CHALLENGE_LEVEL SPEED_CHALLENGE_LEVEL ATTACK_CHALLENGE_LEVEL CONTROL_LEVEL PLAYER_INPUT_WAIT SPEED SOUND_VOLUME MAX_GAME_OBJECTS MAX_LAYERS gameControlFidelity
var GameConfigurationCentral__sinit int64 = 0
var GameConfigurationCentral__sv_SINGLETON int64 = 0
func GameConfigurationCentral__sget_SINGLETON() int64 {
    GameConfigurationCentral__clinit()
    return GameConfigurationCentral__sv_SINGLETON
    return 0
}
func GameConfigurationCentral__sset_SINGLETON(v int64) int64 {
    GameConfigurationCentral__clinit()
    GameConfigurationCentral__sv_SINGLETON = v
    return v
    return 0
}
func GameConfigurationCentral__clinit() int64 {
    if (GameConfigurationCentral__sinit != 0) {
        return 0
    }
    GameConfigurationCentral__sinit = 1
    Object__clinit()
    GameConfigurationCentral__sv_SINGLETON = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    return 0
    return 0
}
func GameConfigurationCentral__initFields(this int64) int64 {
    GameConfigurationCentral__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    GameConfigurationCentral__uset_gameControlFidelity(this, 36)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GameConfigurationCentral__s_getInstance_0() int64 {
    GameConfigurationCentral__clinit()
        if jt(jb(GameConfigurationCentral__sget_SINGLETON() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))) {
            GameConfigurationCentral__sset_SINGLETON(GameConfigurationCentral__new_0())
            if (jexc != 0) {
    return 0
    }
        }
        return GameConfigurationCentral__sget_SINGLETON()
    return 0
    return 0
}
func GameConfigurationCentral__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    GameConfigurationCentral__initFields(this)
        var l_smallIntegerSingletonFactory int64 = SmallIntegerSingletonFactory__s_getInstance_0()
        _ = l_smallIntegerSingletonFactory
        if (jexc != 0) {
    return 0
    }
        GameConfigurationCentral__uset_SCALE(this, GameConfiguration__new_4(jr_literal(&jls_b90eb62ab5bd, "Scale"), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 2), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 2), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 3)))
        if (jexc != 0) {
    return 0
    }
        GameConfigurationCentral__uset_ORIENTATION(this, GameConfiguration__new_4(jr_literal(&jls_5ca6f4f01158, "Orientation"), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 0), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 0), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 8)))
        if (jexc != 0) {
    return 0
    }
        GameConfigurationCentral__uset_SENSOR_UPDATE_RATE(this, GameConfiguration__new_4(jr_literal(&jls_28dc7e7c9b7f, "Sensor Update Rate"), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 0), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 0), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 3)))
        if (jexc != 0) {
    return 0
    }
        GameConfigurationCentral__uset_VIBRATION(this, GameConfiguration__new_4(jr_literal(&jls_1e037f80ab5f, "Vibration"), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 0), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 0), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 3)))
        if (jexc != 0) {
    return 0
    }
        GameConfigurationCentral__uset_CHALLENGE_LEVEL(this, GameConfiguration__new_4(jr_literal(&jls_4bc3ac94f084, "Global Challenge Level"), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 3), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 1), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 10)))
        if (jexc != 0) {
    return 0
    }
        GameConfigurationCentral__uset_COLLIDE_DAMAGE(this, GameConfiguration__new_4(jr_literal(&jls_d319c3d9e7a0, "Collide Damage Challenge Level"), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 3), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 1), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 10)))
        if (jexc != 0) {
    return 0
    }
        GameConfigurationCentral__uset_DURABILITY_CHALLENGE_LEVEL(this, GameConfiguration__new_4(jr_literal(&jls_ae925c1f139e, "Enemy Durability Challenge Level"), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 3), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 1), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 10)))
        if (jexc != 0) {
    return 0
    }
        GameConfigurationCentral__uset_SPEED_CHALLENGE_LEVEL(this, GameConfiguration__new_4(jr_literal(&jls_6a44cc274730, "Enemy Speed Challenge Level"), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 3), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 1), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 10)))
        if (jexc != 0) {
    return 0
    }
        GameConfigurationCentral__uset_ATTACK_CHALLENGE_LEVEL(this, GameConfiguration__new_4(jr_literal(&jls_d90fbc59c097, "Enemy Attack Challenge Level"), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 3), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 1), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 10)))
        if (jexc != 0) {
    return 0
    }
        GameConfigurationCentral__uset_CONTROL_LEVEL(this, GameConfiguration__new_4(jr_literal(&jls_e6f55f189a2c, "Control Fidelity"), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 5), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 1), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 10)))
        if (jexc != 0) {
    return 0
    }
        GameConfigurationCentral__uset_PLAYER_INPUT_WAIT(this, GameConfiguration__new_4(jr_literal(&jls_66f8082faaf9, "Input Wait"), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 5), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 1), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 10)))
        if (jexc != 0) {
    return 0
    }
        GameConfigurationCentral__uset_SPEED(this, GameConfiguration__new_4(jr_literal(&jls_682779e6894d, "Game Speed (Device Specific)"), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 5), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 1), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 10)))
        if (jexc != 0) {
    return 0
    }
        GameConfigurationCentral__uset_SOUND_VOLUME(this, GameConfiguration__new_4(jr_literal(&jls_7a9d66c2de50, "Sound Volume"), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 6), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 0), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 10)))
        if (jexc != 0) {
    return 0
    }
        GameConfigurationCentral__uset_MAX_GAME_OBJECTS(this, GameConfiguration__new_4(jr_literal(&jls_cdc4ab22888d, "Max Game Objects"), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 20), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 1), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 50)))
        if (jexc != 0) {
    return 0
    }
        GameConfigurationCentral__uset_MAX_LAYERS(this, GameConfiguration__new_4(jr_literal(&jls_73d8c2da92e5, "Max Layers"), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 20), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 1), jm_getAt_1__hI(l_smallIntegerSingletonFactory, 50)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameConfigurationCentral__new_0() int64 {
    GameConfigurationCentral__clinit()
    var this int64 = jnew(jcid_GameConfigurationCentral, jsize_GameConfigurationCentral)
    _ = this
    GameConfigurationCentral__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameConfigurationCentral__m_load_1__pO(this int64, p_abeClientInformation int64) int64 {
    var l_abeClientInformation int64 = p_abeClientInformation
    _ = l_abeClientInformation
        var l_commonStrings int64 = CommonStrings__s_getInstance_0()
        _ = l_commonStrings
        if (jexc != 0) {
    return 0
    }
        for {
            var l_smallIntegerSingletonFactory int64 = SmallIntegerSingletonFactory__s_getInstance_0()
            _ = l_smallIntegerSingletonFactory
            if (jexc != 0) {
    break
    }
            var l_keyValuePersistance int64 = GameConfigurationPersistanceSingleton__s_getInstance_0()
            _ = l_keyValuePersistance
            if (jexc != 0) {
    break
    }
            jm_clear_0(l_keyValuePersistance)
            if (jexc != 0) {
    break
    }
            jm_loadAll_1__hO__xAbeClientInformationInterface(l_keyValuePersistance, l_abeClientInformation)
            if (jexc != 0) {
    break
    }
            var l_list int64 = jm_getIds_0(l_keyValuePersistance)
            _ = l_list
            if (jexc != 0) {
    break
    }
            if jt(jb(jm_size_0(l_list) > 0)) {
                var l_hashtable int64 = jm_get_1__hI(l_keyValuePersistance, 0)
                _ = l_hashtable
                if (jexc != 0) {
    break
    }
                var l_anyType int64 = jm_getName_0(GameConfigurationCentral__uget_SCALE(this))
                _ = l_anyType
                if (jexc != 0) {
    break
    }
                var l_value int64 = jm_get_1__hO__xAny(l_hashtable, l_anyType)
                _ = l_value
                if (jexc != 0) {
    break
    }
                jm_setValue_1__hU(GameConfigurationCentral__uget_SCALE(this), jm_getAt_1__hI(l_smallIntegerSingletonFactory, jm_intValue_0(Integer__s_valueOfString_1(l_value))))
                if (jexc != 0) {
    break
    }
            } else {
                jm_putF_3__hSOS(GameConfigurationCentral__uget_logUtil(this), jr_literal(&jls_423d80cdda55, "No Game Configuration To Load"), this, jgetf_LOAD(l_commonStrings))
                if (jexc != 0) {
    break
    }
            }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_put_4__hSOSU(GameConfigurationCentral__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jgetf_LOAD(l_commonStrings), l_e)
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
func GameConfigurationCentral__m_setGameControlFidelity_1__pI(this int64, p_gameControlFidelity int64) int64 {
    var l_gameControlFidelity int64 = p_gameControlFidelity
    _ = l_gameControlFidelity
        GameConfigurationCentral__uset_gameControlFidelity(this, l_gameControlFidelity)
    return 0
    return 0
}
func GameConfigurationCentral__m_getGameControlFidelity_0(this int64) int64 {
        return GameConfigurationCentral__uget_gameControlFidelity(this)
    return 0
    return 0
}
func GameConfigurationCentral__m_toString_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        var l_commonStrings int64 = CommonSeps__s_getInstance_0()
        _ = l_commonStrings
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_COMMA_SEP(l_commonStrings))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(GameConfigurationCentral__uget_SCALE(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_EQUALS(l_commonStrings))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_intValue_0(jm_getValue_0(GameConfigurationCentral__uget_SCALE(this))))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_COMMA_SEP(l_commonStrings))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(GameConfigurationCentral__uget_ORIENTATION(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_EQUALS(l_commonStrings))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_intValue_0(jm_getValue_0(GameConfigurationCentral__uget_ORIENTATION(this))))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_COMMA_SEP(l_commonStrings))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(GameConfigurationCentral__uget_SENSOR_UPDATE_RATE(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_EQUALS(l_commonStrings))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_intValue_0(jm_getValue_0(GameConfigurationCentral__uget_SENSOR_UPDATE_RATE(this))))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_COMMA_SEP(l_commonStrings))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(GameConfigurationCentral__uget_VIBRATION(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_EQUALS(l_commonStrings))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_intValue_0(jm_getValue_0(GameConfigurationCentral__uget_VIBRATION(this))))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_COMMA_SEP(l_commonStrings))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(GameConfigurationCentral__uget_CHALLENGE_LEVEL(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_EQUALS(l_commonStrings))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_intValue_0(jm_getValue_0(GameConfigurationCentral__uget_CHALLENGE_LEVEL(this))))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_COMMA_SEP(l_commonStrings))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(GameConfigurationCentral__uget_COLLIDE_DAMAGE(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_EQUALS(l_commonStrings))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_intValue_0(jm_getValue_0(GameConfigurationCentral__uget_COLLIDE_DAMAGE(this))))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_COMMA_SEP(l_commonStrings))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(GameConfigurationCentral__uget_DURABILITY_CHALLENGE_LEVEL(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_EQUALS(l_commonStrings))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_intValue_0(jm_getValue_0(GameConfigurationCentral__uget_DURABILITY_CHALLENGE_LEVEL(this))))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_COMMA_SEP(l_commonStrings))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(GameConfigurationCentral__uget_SPEED_CHALLENGE_LEVEL(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_EQUALS(l_commonStrings))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_intValue_0(jm_getValue_0(GameConfigurationCentral__uget_SPEED_CHALLENGE_LEVEL(this))))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_COMMA_SEP(l_commonStrings))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(GameConfigurationCentral__uget_ATTACK_CHALLENGE_LEVEL(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_EQUALS(l_commonStrings))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_intValue_0(jm_getValue_0(GameConfigurationCentral__uget_ATTACK_CHALLENGE_LEVEL(this))))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_COMMA_SEP(l_commonStrings))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(GameConfigurationCentral__uget_CONTROL_LEVEL(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_EQUALS(l_commonStrings))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_intValue_0(jm_getValue_0(GameConfigurationCentral__uget_CONTROL_LEVEL(this))))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_COMMA_SEP(l_commonStrings))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(GameConfigurationCentral__uget_SPEED(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_EQUALS(l_commonStrings))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_intValue_0(jm_getValue_0(GameConfigurationCentral__uget_SPEED(this))))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_COMMA_SEP(l_commonStrings))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(GameConfigurationCentral__uget_MAX_GAME_OBJECTS(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_EQUALS(l_commonStrings))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_intValue_0(jm_getValue_0(GameConfigurationCentral__uget_MAX_GAME_OBJECTS(this))))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_COMMA_SEP(l_commonStrings))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_getName_0(GameConfigurationCentral__uget_MAX_LAYERS(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_EQUALS(l_commonStrings))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_intValue_0(jm_getValue_0(GameConfigurationCentral__uget_MAX_LAYERS(this))))
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
var jls_b90eb62ab5bd int64 = 0
var jls_5ca6f4f01158 int64 = 0
var jls_28dc7e7c9b7f int64 = 0
var jls_1e037f80ab5f int64 = 0
var jls_4bc3ac94f084 int64 = 0
var jls_d319c3d9e7a0 int64 = 0
var jls_ae925c1f139e int64 = 0
var jls_6a44cc274730 int64 = 0
var jls_d90fbc59c097 int64 = 0
var jls_e6f55f189a2c int64 = 0
var jls_66f8082faaf9 int64 = 0
var jls_682779e6894d int64 = 0
var jls_7a9d66c2de50 int64 = 0
var jls_cdc4ab22888d int64 = 0
var jls_73d8c2da92e5 int64 = 0
var jls_423d80cdda55 int64 = 0


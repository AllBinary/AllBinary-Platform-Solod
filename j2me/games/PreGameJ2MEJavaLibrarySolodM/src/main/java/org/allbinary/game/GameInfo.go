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

// jclass GameInfo extends Object
// jfield GameInfo logUtil gameInfoData gameType gameMode playerType highestLevel currentLevel NEW_LEVEL SET_CURRENT_LEVEL NEXT_GAME_LEVEL
var GameInfo__sinit int64 = 0
var GameInfo__sv_NONE int64 = 0
func GameInfo__sget_NONE() int64 {
    GameInfo__clinit()
    return GameInfo__sv_NONE
    return 0
}
func GameInfo__sset_NONE(v int64) int64 {
    GameInfo__clinit()
    GameInfo__sv_NONE = v
    return v
    return 0
}
var GameInfo__sv_LEVEL_NAME int64 = 0
func GameInfo__sget_LEVEL_NAME() int64 {
    GameInfo__clinit()
    return GameInfo__sv_LEVEL_NAME
    return 0
}
func GameInfo__sset_LEVEL_NAME(v int64) int64 {
    GameInfo__clinit()
    GameInfo__sv_LEVEL_NAME = v
    return v
    return 0
}
func GameInfo__clinit() int64 {
    if (GameInfo__sinit != 0) {
        return 0
    }
    GameInfo__sinit = 1
    Object__clinit()
    GameInfo__sv_NONE = GameInfo__new_5(jgetf_NONE(GameTypeFactory__s_getInstance_0()), GameMode__sget_NONE(), jgetf_PLAYER_TYPE_ONE(PlayerTypesFactory__s_getInstance_0()), (-1), (-1))
    GameInfo__sv_LEVEL_NAME = jr_literal(&jls_cea00a4d4ff4, "LEVEL")
    return 0
    return 0
}
func GameInfo__initFields(this int64) int64 {
    GameInfo__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    GameInfo__uset_gameInfoData(this, GameInfoData__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    GameInfo__uset_NEW_LEVEL(this, jr_literal(&jls_2eec4b0846a3, "New Level: "))
    if (jexc != 0) {
        return 0
    }
    GameInfo__uset_SET_CURRENT_LEVEL(this, jr_literal(&jls_51cc87ac9e1f, "setCurrentLevel"))
    if (jexc != 0) {
        return 0
    }
    GameInfo__uset_NEXT_GAME_LEVEL(this, jr_literal(&jls_86dcb7258cda, "nextGameLevel"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GameInfo__init_5(this int64, p_gameType int64, p_gameMode int64, p_playerType int64, p_highestLevel int64, p_currentLevel int64) int64 {
    var l_gameType int64 = p_gameType
    _ = l_gameType
    var l_gameMode int64 = p_gameMode
    _ = l_gameMode
    var l_playerType int64 = p_playerType
    _ = l_playerType
    var l_highestLevel int64 = p_highestLevel
    _ = l_highestLevel
    var l_currentLevel int64 = p_currentLevel
    _ = l_currentLevel
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    GameInfo__initFields(this)
        GameInfo__uset_gameType(this, l_gameType)
        GameInfo__uset_gameMode(this, l_gameMode)
        jm_setHighestLevel_1__hI(this, l_highestLevel)
        if (jexc != 0) {
    return 0
    }
        GameInfo__uset_currentLevel(this, l_currentLevel)
        GameInfo__uset_playerType(this, l_playerType)
    return 0
    return 0
}
func GameInfo__new_5(p_gameType int64, p_gameMode int64, p_playerType int64, p_highestLevel int64, p_currentLevel int64) int64 {
    GameInfo__clinit()
    var this int64 = jnew(jcid_GameInfo, jsize_GameInfo)
    _ = this
    GameInfo__init_5(this, p_gameType, p_gameMode, p_playerType, p_highestLevel, p_currentLevel)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameInfo__m_getGameType_0(this int64) int64 {
        return GameInfo__uget_gameType(this)
    return 0
    return 0
}
func GameInfo__m_getGameMode_0(this int64) int64 {
        return GameInfo__uget_gameMode(this)
    return 0
    return 0
}
func GameInfo__m_getPlayerType_0(this int64) int64 {
        return GameInfo__uget_playerType(this)
    return 0
    return 0
}
func GameInfo__m_getHighestLevel_0(this int64) int64 {
        return GameInfo__uget_highestLevel(this)
    return 0
    return 0
}
func GameInfo__m_setHighestLevel_1__pI(this int64, p_highestLevel int64) int64 {
    var l_highestLevel int64 = p_highestLevel
    _ = l_highestLevel
        GameInfo__uset_highestLevel(this, l_highestLevel)
    return 0
    return 0
}
func GameInfo__m_getCurrentLevel_0(this int64) int64 {
        return GameInfo__uget_currentLevel(this)
    return 0
    return 0
}
func GameInfo__m_setCurrentLevel_1__pI(this int64, p_currentLevel int64) int64 {
    var l_currentLevel int64 = p_currentLevel
    _ = l_currentLevel
        GameInfo__uset_currentLevel(this, l_currentLevel)
        jm_putF_3__hSOS(GameInfo__uget_logUtil(this), jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), GameInfo__uget_NEW_LEVEL(this)), jm_getCurrentLevel_0(this))), this, GameInfo__uget_SET_CURRENT_LEVEL(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameInfo__m_nextGameLevel_0(this int64) int64 {
        if jt(jb(jm_getCurrentLevel_0(this) < jm_getHighestLevel_0(this))) {
            GameInfo__uset_currentLevel(this, ji(GameInfo__uget_currentLevel(this) + 1))
        }
        jm_putF_3__hSOS(GameInfo__uget_logUtil(this), jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jgetf_NEXT(CommonLabels__s_getInstance_0())), jgetf_SPACE(CommonSeps__s_getInstance_0())), GameInfo__uget_NEW_LEVEL(this)), jm_getCurrentLevel_0(this))), this, GameInfo__uget_NEXT_GAME_LEVEL(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameInfo__m_previousGameLevel_0(this int64) int64 {
        if jt(jb(jm_getCurrentLevel_0(this) > 1)) {
            GameInfo__uset_currentLevel(this, ji(GameInfo__uget_currentLevel(this) - 1))
        }
    return 0
    return 0
}
func GameInfo__m_isLastLevel_0(this int64) int64 {
        if jt(jb(jm_getCurrentLevel_0(this) >= jm_getHighestLevel_0(this))) {
            return 1
        } else {
            return 0
        }
    return 0
    return 0
}
func GameInfo__m_toHashtable_0(this int64) int64 {
        var l_hashtable int64 = jm_createHashtable_0(StdUtil__s_getInstance_0())
        _ = l_hashtable
        if (jexc != 0) {
    return 0
    }
        jm_put_2__hSS(l_hashtable, jgetf_GAME_TYPE(GameInfo__uget_gameInfoData(this)), jm_toString_0(jm_getGameType_0(this)))
        if (jexc != 0) {
    return 0
    }
        jm_put_2__hSS(l_hashtable, jgetf_GAME_MODE(GameInfo__uget_gameInfoData(this)), jm_toString_0(GameInfo__uget_gameMode(this)))
        if (jexc != 0) {
    return 0
    }
        jm_put_2__hSS(l_hashtable, jgetf_PLAYER_TYPE(GameInfo__uget_gameInfoData(this)), jm_toString_0(GameInfo__uget_playerType(this)))
        if (jexc != 0) {
    return 0
    }
        jm_put_2__hSS(l_hashtable, jgetf_HIGHEST_LEVEL(GameInfo__uget_gameInfoData(this)), jr_strOfLong(jm_getHighestLevel_0(this)))
        if (jexc != 0) {
    return 0
    }
        jm_put_2__hSS(l_hashtable, jgetf_CURRENT_LEVEL(GameInfo__uget_gameInfoData(this)), jr_strOfLong(GameInfo__uget_currentLevel(this)))
        if (jexc != 0) {
    return 0
    }
        return l_hashtable
    return 0
    return 0
}
func GameInfo__m_toString_0(this int64) int64 {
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
        jm_append_1__hS(l_stringBuffer, jgetf_GAME_TYPE(GameInfo__uget_gameInfoData(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_EQUALS(l_commonSeps))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_0(jm_getGameType_0(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_COMMA_SEP(l_commonSeps))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_GAME_MODE(GameInfo__uget_gameInfoData(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_EQUALS(l_commonSeps))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_0(GameInfo__uget_gameMode(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_COMMA_SEP(l_commonSeps))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_PLAYER_TYPE(GameInfo__uget_gameInfoData(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_EQUALS(l_commonSeps))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_1__hO(StringUtil__s_getInstance_0(), GameInfo__uget_playerType(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_COMMA_SEP(l_commonSeps))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_HIGHEST_LEVEL(GameInfo__uget_gameInfoData(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_EQUALS(l_commonSeps))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_getHighestLevel_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_COMMA_SEP(l_commonSeps))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_CURRENT_LEVEL(GameInfo__uget_gameInfoData(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_EQUALS(l_commonSeps))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, GameInfo__uget_currentLevel(this))
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
var jls_cea00a4d4ff4 int64 = 0
var jls_2eec4b0846a3 int64 = 0
var jls_51cc87ac9e1f int64 = 0
var jls_86dcb7258cda int64 = 0


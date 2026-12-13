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
// jpackage org.allbinary.game.score

// jclass HighScoreCommandsBaseFactory extends Object
// jfield HighScoreCommandsBaseFactory logUtil HIGH_SCORE_COMMANDS
var HighScoreCommandsBaseFactory__sinit int64 = 0
func HighScoreCommandsBaseFactory__clinit() int64 {
    if (HighScoreCommandsBaseFactory__sinit != 0) {
        return 0
    }
    HighScoreCommandsBaseFactory__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func HighScoreCommandsBaseFactory__initFields(this int64) int64 {
    HighScoreCommandsBaseFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func HighScoreCommandsBaseFactory__init_1(this int64, p_HIGH_SCORE_COMMANDS int64) int64 {
    var l_HIGH_SCORE_COMMANDS int64 = p_HIGH_SCORE_COMMANDS
    _ = l_HIGH_SCORE_COMMANDS
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    HighScoreCommandsBaseFactory__initFields(this)
        HighScoreCommandsBaseFactory__uset_HIGH_SCORE_COMMANDS(this, l_HIGH_SCORE_COMMANDS)
    return 0
    return 0
}
func HighScoreCommandsBaseFactory__new_1(p_HIGH_SCORE_COMMANDS int64) int64 {
    HighScoreCommandsBaseFactory__clinit()
    var this int64 = jnew(jcid_HighScoreCommandsBaseFactory, jsize_HighScoreCommandsBaseFactory)
    _ = this
    HighScoreCommandsBaseFactory__init_1(this, p_HIGH_SCORE_COMMANDS)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func HighScoreCommandsBaseFactory__m_isHighScoreCommand_1__pO(this int64, p_command int64) int64 {
    var l_command int64 = p_command
    _ = l_command
        {
            var l_index int64 = ji(jr_alen(HighScoreCommandsBaseFactory__uget_HIGH_SCORE_COMMANDS(this)) - 1)
        _ = l_index
            var jfirst_N69092 bool = true
_ = jfirst_N69092
            for {
                if (!jfirst_N69092) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N69092 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            if jt(jb(l_command == jr_aget(HighScoreCommandsBaseFactory__uget_HIGH_SCORE_COMMANDS(this), l_index))) {
                return 1
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return 0
    return 0
    return 0
}
func HighScoreCommandsBaseFactory__m_getIndex_1__pO(this int64, p_command int64) int64 {
    var l_command int64 = p_command
    _ = l_command
        {
            var l_index int64 = ji(jr_alen(HighScoreCommandsBaseFactory__uget_HIGH_SCORE_COMMANDS(this)) - 1)
        _ = l_index
            var jfirst_N69295 bool = true
_ = jfirst_N69295
            for {
                if (!jfirst_N69295) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N69295 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            if jt(jb(l_command == jr_aget(HighScoreCommandsBaseFactory__uget_HIGH_SCORE_COMMANDS(this), l_index))) {
                return l_index
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        jthrow(Exception__new_1(jr_literal(&jls_81cef340df54, "No Such Command")))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_81cef340df54 int64 = 0


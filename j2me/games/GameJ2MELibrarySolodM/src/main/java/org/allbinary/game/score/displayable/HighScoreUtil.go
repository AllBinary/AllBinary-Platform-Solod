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
// jpackage org.allbinary.game.score.displayable

// jclass HighScoreUtil extends Object implements HighScoresResultsListener
// jfield HighScoreUtil logUtil commonStrings highScoresFactoryInterface highScoresArray highScore abeClientInformation gameInfo highScoresHelper firstTime
var HighScoreUtil__sinit int64 = 0
var HighScoreUtil__sv_SUBMIT_TEXTBOX_COMMAND int64 = 0
func HighScoreUtil__sget_SUBMIT_TEXTBOX_COMMAND() int64 {
    HighScoreUtil__clinit()
    return HighScoreUtil__sv_SUBMIT_TEXTBOX_COMMAND
    return 0
}
func HighScoreUtil__sset_SUBMIT_TEXTBOX_COMMAND(v int64) int64 {
    HighScoreUtil__clinit()
    HighScoreUtil__sv_SUBMIT_TEXTBOX_COMMAND = v
    return v
    return 0
}
func HighScoreUtil__clinit() int64 {
    if (HighScoreUtil__sinit != 0) {
        return 0
    }
    HighScoreUtil__sinit = 1
    Object__clinit()
    HighScoreUtil__sv_SUBMIT_TEXTBOX_COMMAND = Command__new_4(jr_literal(&jls_f8b4e77d8282, "Submit"), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), Command__sget_SCREEN(), 1)
    return 0
    return 0
}
func HighScoreUtil__initFields(this int64) int64 {
    HighScoreUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    HighScoreUtil__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    HighScoreUtil__uset_firstTime(this, 1)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func HighScoreUtil__init_7(this int64, p_highScoresFactoryInterface int64, p_highScoresHelper int64, p_abeClientInformation int64, p_gameInfo int64, p_cmdListener int64, p_name int64, p_highScore int64) int64 {
    var l_highScoresFactoryInterface int64 = p_highScoresFactoryInterface
    _ = l_highScoresFactoryInterface
    var l_highScoresHelper int64 = p_highScoresHelper
    _ = l_highScoresHelper
    var l_abeClientInformation int64 = p_abeClientInformation
    _ = l_abeClientInformation
    var l_gameInfo int64 = p_gameInfo
    _ = l_gameInfo
    var l_cmdListener int64 = p_cmdListener
    _ = l_cmdListener
    var l_name int64 = p_name
    _ = l_name
    var l_highScore int64 = p_highScore
    _ = l_highScore
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    HighScoreUtil__initFields(this)
        HighScoreUtil__uset_highScoresFactoryInterface(this, l_highScoresFactoryInterface)
        HighScoreUtil__uset_highScoresHelper(this, l_highScoresHelper)
        HighScoreUtil__uset_highScoresArray(this, jm_getHighScoresArray_0(HighScoreUtil__uget_highScoresHelper(this)))
        if (jexc != 0) {
    return 0
    }
        HighScoreUtil__uset_highScore(this, l_highScore)
        HighScoreUtil__uset_abeClientInformation(this, l_abeClientInformation)
        HighScoreUtil__uset_gameInfo(this, l_gameInfo)
    return 0
    return 0
}
func HighScoreUtil__new_7(p_highScoresFactoryInterface int64, p_highScoresHelper int64, p_abeClientInformation int64, p_gameInfo int64, p_cmdListener int64, p_name int64, p_highScore int64) int64 {
    HighScoreUtil__clinit()
    var this int64 = jnew(jcid_HighScoreUtil, jsize_HighScoreUtil)
    _ = this
    HighScoreUtil__init_7(this, p_highScoresFactoryInterface, p_highScoresHelper, p_abeClientInformation, p_gameInfo, p_cmdListener, p_name, p_highScore)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func HighScoreUtil__m_setHighScoresArray_1__pA(this int64, p_highScoresArray int64) int64 {
    var l_highScoresArray int64 = p_highScoresArray
    _ = l_highScoresArray
        HighScoreUtil__uset_highScoresArray(this, l_highScoresArray)
        HighScoreUtil__uset_firstTime(this, 0)
        jm_saveHighScore_0(this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func HighScoreUtil__m_update_1__pS(this int64, p_name int64) int64 {
    var l_name int64 = p_name
    _ = l_name
        jm_save_3__hOOS(HighScoreNamePersistanceSingleton__s_getInstance_0(), HighScoreUtil__uget_abeClientInformation(this), HighScoreUtil__uget_gameInfo(this), l_name)
        if (jexc != 0) {
    return 0
    }
        jm_setName_1__hS(HighScoreUtil__uget_highScore(this), l_name)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func HighScoreUtil__m_saveHighScore_0(this int64) int64 {
        jm_putF_3__hSOS(HighScoreUtil__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jgetf_START(HighScoreUtil__uget_commonStrings(this))), jm_toString_1__hO(StringUtil__s_getInstance_0(), HighScoreUtil__uget_highScore(this)))), this, jr_literal(&jls_68eaf66786b5, "saveHighScore"))
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jr_alen(HighScoreUtil__uget_highScoresArray(this))
        _ = l_size
        if jt(jb(jt(HighScoreUtil__uget_firstTime(this)) && jt(jb(l_size == 0)))) {
            jm_putF_3__hSOS(HighScoreUtil__uget_logUtil(this), jr_literal(&jls_2cdaa0d3f4a9, "Games canvas did not give us any HighScores"), this, jr_literal(&jls_68eaf66786b5, "saveHighScore"))
            if (jexc != 0) {
    return 0
    }
            jm_fetchHighScores_2__hOO(HighScoreUtil__uget_highScoresFactoryInterface(this), HighScoreUtil__uget_gameInfo(this), this)
            if (jexc != 0) {
    return 0
    }
            return 0
        }
        var l_highScores int64 = 0
        _ = l_highScores
        var l_highScoresAsString int64 = 0
        _ = l_highScoresAsString
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N80081 bool = true
_ = jfirst_N80081
            for {
                if (!jfirst_N80081) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N80081 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_highScores = jr_aget(HighScoreUtil__uget_highScoresArray(this), l_index)
            if (jexc != 0) {
    break
    }
            jm_addHighScore_1__hO(l_highScores, HighScoreUtil__uget_highScore(this))
            if (jexc != 0) {
    break
    }
            l_highScoresAsString = jm_toString_0(l_highScores)
            if (jexc != 0) {
    break
    }
            jm_putF_3__hSOS(HighScoreUtil__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_47ab80c170b1, "Added/Adding Score: ")), l_highScoresAsString)), this, jr_literal(&jls_68eaf66786b5, "saveHighScore"))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        jm_setHighScoresArray_1__hA(HighScoreUtil__uget_highScoresHelper(this), HighScoreUtil__uget_highScoresArray(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func HighScoreUtil__m_submit_1__pO(this int64, p_myCanvas int64) int64 {
    var l_myCanvas int64 = p_myCanvas
    _ = l_myCanvas
        var l_commandListener int64 = jm_getCustomCommandListener_0(l_myCanvas)
        _ = l_commandListener
        if (jexc != 0) {
    return 0
    }
        jm_commandAction_2__hOO(l_commandListener, HighScoreUtil__sget_SUBMIT_TEXTBOX_COMMAND(), l_myCanvas)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_f8b4e77d8282 int64 = 0
var jls_68eaf66786b5 int64 = 0
var jls_2cdaa0d3f4a9 int64 = 0
var jls_47ab80c170b1 int64 = 0


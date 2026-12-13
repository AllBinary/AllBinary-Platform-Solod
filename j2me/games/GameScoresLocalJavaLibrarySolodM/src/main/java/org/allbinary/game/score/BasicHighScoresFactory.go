// Generated Code Do Not Modify
// jpackage org.allbinary.game.score

// jclass BasicHighScoresFactory extends HighScoresBase
// jfield BasicHighScoresFactory logUtil abeClientInformation highScoresArray TOP SCORES PERSONAL_HIGH_SCORES FETCH
var BasicHighScoresFactory__sinit int64 = 0
func BasicHighScoresFactory__clinit() int64 {
    if (BasicHighScoresFactory__sinit != 0) {
        return 0
    }
    BasicHighScoresFactory__sinit = 1
    HighScoresBase__clinit()
    return 0
    return 0
}
func BasicHighScoresFactory__initFields(this int64) int64 {
    BasicHighScoresFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    BasicHighScoresFactory__uset_highScoresArray(this, jr_newArray(1))
    if (jexc != 0) {
        return 0
    }
    BasicHighScoresFactory__uset_TOP(this, jr_literal(&jls_ec57530a6ce6, "Top"))
    if (jexc != 0) {
        return 0
    }
    BasicHighScoresFactory__uset_SCORES(this, jr_literal(&jls_8235a7e8b049, "Scores"))
    if (jexc != 0) {
        return 0
    }
    BasicHighScoresFactory__uset_PERSONAL_HIGH_SCORES(this, jr_literal(&jls_17e4a944d4da, "Personal Top Scores"))
    if (jexc != 0) {
        return 0
    }
    BasicHighScoresFactory__uset_FETCH(this, jr_literal(&jls_9d7787e57b0e, "fetchHighScores"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BasicHighScoresFactory__init_2(this int64, p_abeClientInformation int64, p_softwareInformation int64) int64 {
    var l_abeClientInformation int64 = p_abeClientInformation
    _ = l_abeClientInformation
    var l_softwareInformation int64 = p_softwareInformation
    _ = l_softwareInformation
    HighScoresBase__init_0(this)
    if (jexc != 0) {
        return 0
    }
    BasicHighScoresFactory__initFields(this)
        BasicHighScoresFactory__uset_abeClientInformation(this, l_abeClientInformation)
    return 0
    return 0
}
func BasicHighScoresFactory__new_2(p_abeClientInformation int64, p_softwareInformation int64) int64 {
    BasicHighScoresFactory__clinit()
    var this int64 = jnew(jcid_BasicHighScoresFactory, jsize_BasicHighScoresFactory)
    _ = this
    BasicHighScoresFactory__init_2(this, p_abeClientInformation, p_softwareInformation)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicHighScoresFactory__m_fetchHighScores_2__pOO(this int64, p_gameInfo int64, p_highScoresResultsListener int64) int64 {
    var l_gameInfo int64 = p_gameInfo
    _ = l_gameInfo
    var l_highScoresResultsListener int64 = p_highScoresResultsListener
    _ = l_highScoresResultsListener
        jm_putF_3__hSOS(BasicHighScoresFactory__uget_logUtil(this), jr_literal(&jls_3db3d4319830, "Getting Local HighScores"), this, BasicHighScoresFactory__uget_FETCH(this))
        if (jexc != 0) {
    return 0
    }
        jm_fetchHighScoresPreload_3__hOOZ__xGameInfo_HighScoresResultsListener_boolean(this, l_gameInfo, l_highScoresResultsListener, 1)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicHighScoresFactory__m_fetchHighScoresPreload_3__pOOZ(this int64, p_gameInfo int64, p_highScoresResultsListener int64, p_preload int64) int64 {
    var l_gameInfo int64 = p_gameInfo
    _ = l_gameInfo
    var l_highScoresResultsListener int64 = p_highScoresResultsListener
    _ = l_highScoresResultsListener
    var l_preload int64 = p_preload
    _ = l_preload
        for {
            jr_aset(BasicHighScoresFactory__uget_highScoresArray(this), 0, RecordStoreHighScores__s_getInstance_6__hOOSSSO(BasicHighScoresFactory__uget_abeClientInformation(this), l_gameInfo, BasicHighScoresFactory__uget_TOP(this), BasicHighScoresFactory__uget_PERSONAL_HIGH_SCORES(this), BasicHighScoresFactory__uget_SCORES(this), ScoreComparator__new_1(1)))
            if (jexc != 0) {
    break
    }
            jm_setHighScoresArray_1__hA(l_highScoresResultsListener, BasicHighScoresFactory__uget_highScoresArray(this))
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_put_4__hSOSU(BasicHighScoresFactory__uget_logUtil(this), jgetf_EXCEPTION(BasicHighScoresFactory__uget_commonStrings(this)), this, BasicHighScoresFactory__uget_FETCH(this), l_e)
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
func BasicHighScoresFactory__m_createHighScoresHelper_0(this int64) int64 {
        return HighScoresHelper2__new_0()
    return 0
    return 0
}
func BasicHighScoresFactory__s_loaded_1__pI(p_index2 int64) int64 {
    BasicHighScoresFactory__clinit()
    var l_index2 int64 = p_index2
    _ = l_index2
        if jt(jb(l_index2 >= 0)) {
            return 1
        }
        return 0
    return 0
    return 0
}
var jls_ec57530a6ce6 int64 = 0
var jls_8235a7e8b049 int64 = 0
var jls_17e4a944d4da int64 = 0
var jls_9d7787e57b0e int64 = 0
var jls_3db3d4319830 int64 = 0


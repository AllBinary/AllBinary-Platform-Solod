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

// jclass ScoreComparator extends Object implements RecordComparator
// jfield ScoreComparator logUtil isHighestBest
var ScoreComparator__sinit int64 = 0
func ScoreComparator__clinit() int64 {
    if (ScoreComparator__sinit != 0) {
        return 0
    }
    ScoreComparator__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func ScoreComparator__initFields(this int64) int64 {
    ScoreComparator__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func ScoreComparator__init_1(this int64, p_isHighestBest int64) int64 {
    var l_isHighestBest int64 = p_isHighestBest
    _ = l_isHighestBest
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    ScoreComparator__initFields(this)
        ScoreComparator__uset_isHighestBest(this, l_isHighestBest)
    return 0
    return 0
}
func ScoreComparator__new_1(p_isHighestBest int64) int64 {
    ScoreComparator__clinit()
    var this int64 = jnew(jcid_ScoreComparator, jsize_ScoreComparator)
    _ = this
    ScoreComparator__init_1(this, p_isHighestBest)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ScoreComparator__m_getBestScore_0(this int64) int64 {
        var jif_N69378 int64 = 0
    if jt(ScoreComparator__uget_isHighestBest(this)) {
    jif_N69378 = Long__sget_MAX_VALUE()
    } else {
    jif_N69378 = 0
    }
    return jif_N69378
    return 0
    return 0
}
func ScoreComparator__m_compare_2__pAA(this int64, p_recordOne int64, p_recordTwo int64) int64 {
    var l_recordOne int64 = p_recordOne
    _ = l_recordOne
    var l_recordTwo int64 = p_recordTwo
    _ = l_recordTwo
        var l_byteArrayInputStreamOne int64 = ByteArrayInputStream__new_1(l_recordOne)
        _ = l_byteArrayInputStreamOne
        if (jexc != 0) {
    return 0
    }
        var l_inputStreamOne int64 = DataInputStream__new_1(l_byteArrayInputStreamOne)
        _ = l_inputStreamOne
        if (jexc != 0) {
    return 0
    }
        var l_byteArrayInputStreamTwo int64 = ByteArrayInputStream__new_1(l_recordTwo)
        _ = l_byteArrayInputStreamTwo
        if (jexc != 0) {
    return 0
    }
        var l_inputStreamTwo int64 = DataInputStream__new_1(l_byteArrayInputStreamTwo)
        _ = l_inputStreamTwo
        if (jexc != 0) {
    return 0
    }
        var l_scoreOne int64 = 0
        _ = l_scoreOne
        var l_scoreTwo int64 = 0
        _ = l_scoreTwo
        for {
            jm_readUTF_0(l_inputStreamOne)
            if (jexc != 0) {
    break
    }
            jm_readUTF_0(l_inputStreamTwo)
            if (jexc != 0) {
    break
    }
            l_scoreOne = jm_readLong_0(l_inputStreamOne)
            if (jexc != 0) {
    break
    }
            l_scoreTwo = jm_readLong_0(l_inputStreamTwo)
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_EOFException))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            var l_commonStrings int64 = CommonStrings__s_getInstance_0()
            _ = l_commonStrings
            if (jexc != 0) {
    return 0
    }
            jm_put_4__hSOSU(ScoreComparator__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jr_literal(&jls_50a157951134, "compare"), l_e)
            if (jexc != 0) {
    return 0
    }
        } else if (jexc != 0 && (jr_catch(jcid_IOException))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            var l_commonStrings int64 = CommonStrings__s_getInstance_0()
            _ = l_commonStrings
            if (jexc != 0) {
    return 0
    }
            jm_put_4__hSOSU(ScoreComparator__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jr_literal(&jls_50a157951134, "compare"), l_e)
            if (jexc != 0) {
    return 0
    }
        } else if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            var l_commonStrings int64 = CommonStrings__s_getInstance_0()
            _ = l_commonStrings
            if (jexc != 0) {
    return 0
    }
            jm_put_4__hSOSU(ScoreComparator__uget_logUtil(this), jgetf_EXCEPTION(l_commonStrings), this, jr_literal(&jls_50a157951134, "compare"), l_e)
            if (jexc != 0) {
    return 0
    }
        }
        if (jexc != 0) {
    return 0
    }
        if jt(ScoreComparator__uget_isHighestBest(this)) {
            return jm_getHighTooLow_2__hLL(this, l_scoreOne, l_scoreTwo)
        } else {
            return jm_getLowTooHigh_2__hLL(this, l_scoreOne, l_scoreTwo)
        }
    return 0
    return 0
}
func ScoreComparator__m_getHighTooLow_2__pLL(this int64, p_scoreOne int64, p_scoreTwo int64) int64 {
    var l_scoreOne int64 = p_scoreOne
    _ = l_scoreOne
    var l_scoreTwo int64 = p_scoreTwo
    _ = l_scoreTwo
        if jt(jb(l_scoreOne > l_scoreTwo)) {
            return RecordComparator__sget_PRECEDES()
        } else if jt(jb(l_scoreOne < l_scoreTwo)) {
            return RecordComparator__sget_FOLLOWS()
        } else {
            return RecordComparator__sget_EQUIVALENT()
        }
    return 0
    return 0
}
func ScoreComparator__m_getLowTooHigh_2__pLL(this int64, p_scoreOne int64, p_scoreTwo int64) int64 {
    var l_scoreOne int64 = p_scoreOne
    _ = l_scoreOne
    var l_scoreTwo int64 = p_scoreTwo
    _ = l_scoreTwo
        if jt(jb(l_scoreOne < l_scoreTwo)) {
            return RecordComparator__sget_PRECEDES()
        } else if jt(jb(l_scoreOne > l_scoreTwo)) {
            return RecordComparator__sget_FOLLOWS()
        } else {
            return RecordComparator__sget_EQUIVALENT()
        }
    return 0
    return 0
}
var jls_50a157951134 int64 = 0


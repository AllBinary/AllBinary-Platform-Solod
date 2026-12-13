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

// jclass RecordStoreHighScores extends HighScores
// jfield RecordStoreHighScores logUtil commonStrings platformRecordIdUtil tsUtil RECORD_ID MAXHIGHSCORES gameInfo abeClientInformation recordComparatorInterface
var RecordStoreHighScores__sinit int64 = 0
var RecordStoreHighScores__sv_hashTable int64 = 0
func RecordStoreHighScores__sget_hashTable() int64 {
    RecordStoreHighScores__clinit()
    return RecordStoreHighScores__sv_hashTable
    return 0
}
func RecordStoreHighScores__sset_hashTable(v int64) int64 {
    RecordStoreHighScores__clinit()
    RecordStoreHighScores__sv_hashTable = v
    return v
    return 0
}
func RecordStoreHighScores__clinit() int64 {
    if (RecordStoreHighScores__sinit != 0) {
        return 0
    }
    RecordStoreHighScores__sinit = 1
    HighScores__clinit()
    RecordStoreHighScores__sv_hashTable = jm_createHashtable_0(StdUtil__s_getInstance_0())
    return 0
    return 0
}
func RecordStoreHighScores__initFields(this int64) int64 {
    RecordStoreHighScores__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    RecordStoreHighScores__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    RecordStoreHighScores__uset_platformRecordIdUtil(this, PlatformRecordIdUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    RecordStoreHighScores__uset_tsUtil(this, TsUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    RecordStoreHighScores__uset_RECORD_ID(this, jr_literal(&jls_7b0fa7baa06c, "_HS"))
    if (jexc != 0) {
        return 0
    }
    RecordStoreHighScores__uset_MAXHIGHSCORES(this, 100)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func RecordStoreHighScores__init_6(this int64, p_abeClientInformation int64, p_gameInfo int64, p_name int64, p_heading int64, p_columnTwoHeading int64, p_recordComparatorInterface int64) int64 {
    var l_abeClientInformation int64 = p_abeClientInformation
    _ = l_abeClientInformation
    var l_gameInfo int64 = p_gameInfo
    _ = l_gameInfo
    var l_name int64 = p_name
    _ = l_name
    var l_heading int64 = p_heading
    _ = l_heading
    var l_columnTwoHeading int64 = p_columnTwoHeading
    _ = l_columnTwoHeading
    var l_recordComparatorInterface int64 = p_recordComparatorInterface
    _ = l_recordComparatorInterface
        HighScores__init_3(this, l_name, l_heading, l_columnTwoHeading)
        if (jexc != 0) {
    return 0
    }
        RecordStoreHighScores__initFields(this)
        RecordStoreHighScores__uset_abeClientInformation(this, l_abeClientInformation)
        RecordStoreHighScores__uset_gameInfo(this, l_gameInfo)
        RecordStoreHighScores__uset_recordComparatorInterface(this, l_recordComparatorInterface)
        jm_load_0(this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RecordStoreHighScores__new_6(p_abeClientInformation int64, p_gameInfo int64, p_name int64, p_heading int64, p_columnTwoHeading int64, p_recordComparatorInterface int64) int64 {
    RecordStoreHighScores__clinit()
    var this int64 = jnew(jcid_RecordStoreHighScores, jsize_RecordStoreHighScores)
    _ = this
    RecordStoreHighScores__init_6(this, p_abeClientInformation, p_gameInfo, p_name, p_heading, p_columnTwoHeading, p_recordComparatorInterface)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func RecordStoreHighScores__s_getInstance_6__pOOSSSO(p_abeClientInformation int64, p_gameInfo int64, p_highScoreName int64, p_heading int64, p_columnTwoHeading int64, p_recordComparatorInterface int64) int64 {
    RecordStoreHighScores__clinit()
    var l_abeClientInformation int64 = p_abeClientInformation
    _ = l_abeClientInformation
    var l_gameInfo int64 = p_gameInfo
    _ = l_gameInfo
    var l_highScoreName int64 = p_highScoreName
    _ = l_highScoreName
    var l_heading int64 = p_heading
    _ = l_heading
    var l_columnTwoHeading int64 = p_columnTwoHeading
    _ = l_columnTwoHeading
    var l_recordComparatorInterface int64 = p_recordComparatorInterface
    _ = l_recordComparatorInterface
        var l_highScoresCanBeNull int64 = jm_get_1__hO__xAny(RecordStoreHighScores__sget_hashTable(), l_highScoreName)
        _ = l_highScoresCanBeNull
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_highScoresCanBeNull == 0)) {
            var l_highScores int64 = RecordStoreHighScores__new_6(l_abeClientInformation, l_gameInfo, l_highScoreName, l_heading, l_columnTwoHeading, l_recordComparatorInterface)
            _ = l_highScores
            if (jexc != 0) {
    return 0
    }
            jm_put_2__hSO__xString_HighScores(RecordStoreHighScores__sget_hashTable(), jm_getName_0(l_highScores), l_highScores)
            if (jexc != 0) {
    return 0
    }
            return l_highScores
        }
        return l_highScoresCanBeNull
    return 0
    return 0
}
func RecordStoreHighScores__m_getRecordId_1__pO(this int64, p_abeClientInformation int64) int64 {
    var l_abeClientInformation int64 = p_abeClientInformation
    _ = l_abeClientInformation
        return jm_getRecordId_2__hOS__xAbeClientInformationInterface_String(RecordStoreHighScores__uget_platformRecordIdUtil(this), l_abeClientInformation, jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jgetf_UNDERSCORE(CommonSeps__s_getInstance_0())), jm_getName_0(this)), RecordStoreHighScores__uget_RECORD_ID(this))))
    return 0
    return 0
}
func RecordStoreHighScores__m_addHighScore_1__pO(this int64, p_newHighScore int64) int64 {
    var l_newHighScore int64 = p_newHighScore
    _ = l_newHighScore
        var l_recordStore int64 = NullRecordStore__sget_NULL_RECORD_STORE()
        _ = l_recordStore
        for {
            jm_putF_3__hSOS(RecordStoreHighScores__uget_logUtil(this), jm_toString_0(jm_appendlong_1__hL(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_a98c149eeb72, "Adding HighScore: ")), jm_getScore_0(l_newHighScore))), this, jgetf_ADD(RecordStoreHighScores__uget_commonStrings(this)))
            if (jexc != 0) {
    break
    }
            if jt(jm_isTooManyHighScores_0(this)) {
                jm_putF_3__hSOS(RecordStoreHighScores__uget_logUtil(this), jr_literal(&jls_893a19114c49, "Removing Lowest Score"), this, jgetf_ADD(RecordStoreHighScores__uget_commonStrings(this)))
                if (jexc != 0) {
    break
    }
                jm_removeLowestHighScore_0(this)
                if (jexc != 0) {
    break
    }
            }
            l_recordStore = RecordStore__s_openRecordStore_2__hOZ(jm_getRecordId_1__hO(this, RecordStoreHighScores__uget_abeClientInformation(this)), 1)
            if (jexc != 0) {
    break
    }
            var l_highScoreBytes int64 = jm_getAsBytes_0(l_newHighScore)
            _ = l_highScoreBytes
            if (jexc != 0) {
    break
    }
            var l_recordId int64 = jm_addRecord_3__hAII(l_recordStore, l_highScoreBytes, 0, jr_alen(l_highScoreBytes))
            _ = l_recordId
            if (jexc != 0) {
    break
    }
            jm_load_0(this)
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_RecordStoreException))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_put_4__hSOSU(RecordStoreHighScores__uget_logUtil(this), jgetf_EXCEPTION(RecordStoreHighScores__uget_commonStrings(this)), this, jgetf_ADD(RecordStoreHighScores__uget_commonStrings(this)), l_e)
            if (jexc != 0) {
    return 0
    }
        } else if (jexc != 0 && (jr_catch(jcid_IOException))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_put_4__hSOSU(RecordStoreHighScores__uget_logUtil(this), jgetf_EXCEPTION(RecordStoreHighScores__uget_commonStrings(this)), this, jgetf_ADD(RecordStoreHighScores__uget_commonStrings(this)), l_e)
            if (jexc != 0) {
    return 0
    }
        } else if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_put_4__hSOSU(RecordStoreHighScores__uget_logUtil(this), jgetf_EXCEPTION(RecordStoreHighScores__uget_commonStrings(this)), this, jgetf_ADD(RecordStoreHighScores__uget_commonStrings(this)), l_e)
            if (jexc != 0) {
    return 0
    }
        }
        {
            var jsave_N74249 int64 = jexc
_ = jsave_N74249
            jexc = 0
            for {
                if jt(jb(l_recordStore != 0)) {
                    PreLogUtil__s_put_3__hSOS(jr_literal(&jls_e17fd0fab3a5, "Closing RecordStore"), this, jgetf_ADD(RecordStoreHighScores__uget_commonStrings(this)))
                    if (jexc != 0) {
    break
    }
                    jm_closeRecordStore_0(l_recordStore)
                    if (jexc != 0) {
    break
    }
                }
                break
            }
            if (jexc != 0 && (jr_catch(jcid_RecordStoreException))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                jm_put_4__hSOSU(RecordStoreHighScores__uget_logUtil(this), jgetf_EXCEPTION(RecordStoreHighScores__uget_commonStrings(this)), this, jgetf_ADD(RecordStoreHighScores__uget_commonStrings(this)), l_e)
                if (jexc != 0) {
    return 0
    }
            }
            if (jexc != 0) {
    return 0
    }
            if (jexc == 0) {
    jexc = jsave_N74249
    }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RecordStoreHighScores__m_removeLowestHighScore_0(this int64) int64 {
        var l_recordStore int64 = NullRecordStore__sget_NULL_RECORD_STORE()
        _ = l_recordStore
        for {
            l_recordStore = RecordStore__s_openRecordStore_2__hOZ(jm_getRecordId_1__hO(this, RecordStoreHighScores__uget_abeClientInformation(this)), 1)
            if (jexc != 0) {
    break
    }
            var l_recordEnum int64 = jm_enumerateRecords_3__hUUZ(l_recordStore, NullRecordFilter__sget_NULL_RECORD_FILTER(), NullRecordComparator__sget_NULL_RECORD_COMPARATOR(), 1)
            _ = l_recordEnum
            if (jexc != 0) {
    break
    }
            var l_scoreComparator int64 = (RecordStoreHighScores__uget_recordComparatorInterface(this))
            _ = l_scoreComparator
            var l_bestHighScore int64 = HighScore__new_4((-1), jr_literal(&jls_f6d62a8e6920, "none"), GameInfo__sget_NONE(), jm_getBestScore_0(l_scoreComparator))
            _ = l_bestHighScore
            if (jexc != 0) {
    break
    }
            var l_recordAsBytes int64 = 0
            _ = l_recordAsBytes
            var l_byteArrayInputStream int64 = 0
            _ = l_byteArrayInputStream
            var l_inputStream int64 = 0
            _ = l_inputStream
            for jt(jm_hasNextElement_0(l_recordEnum)) {
                var l_id int64 = jm_nextRecordId_0(l_recordEnum)
                _ = l_id
                if (jexc != 0) {
    break
    }
                l_recordAsBytes = jm_getRecord_2__hOI__xRecordStore_int(RecordStoreHighScores__uget_tsUtil(this), l_recordStore, l_id)
                if (jexc != 0) {
    break
    }
                if jt(jb(l_recordAsBytes != 0)) {
                    l_byteArrayInputStream = ByteArrayInputStream__new_1(l_recordAsBytes)
                    if (jexc != 0) {
    break
    }
                    l_inputStream = DataInputStream__new_1(l_byteArrayInputStream)
                    if (jexc != 0) {
    break
    }
                    var l_name int64 = jm_readUTF_0(l_inputStream)
                    _ = l_name
                    if (jexc != 0) {
    break
    }
                    var l_nextScore int64 = jm_readLong_0(l_inputStream)
                    _ = l_nextScore
                    if (jexc != 0) {
    break
    }
                    var l_nextCurrentHighScore int64 = HighScore__new_4(l_id, l_name, GameInfo__sget_NONE(), l_nextScore)
                    _ = l_nextCurrentHighScore
                    if (jexc != 0) {
    break
    }
                    if jt(jb(jm_compare_2__hUU(RecordStoreHighScores__uget_recordComparatorInterface(this), jm_getAsBytes_0(l_nextCurrentHighScore), jm_getAsBytes_0(l_bestHighScore)) == RecordComparator__sget_FOLLOWS())) {
                        l_bestHighScore = l_nextCurrentHighScore
                    }
                }
            }
            if (jexc != 0) {
    break
    }
            if jt(jb(jm_getId_0(l_bestHighScore) != (-1))) {
                jm_putF_3__hSOS(RecordStoreHighScores__uget_logUtil(this), jm_toString_0(jm_appendlong_1__hL(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_9bea56cf84a4, "Removing Lowest HighScore: ")), jm_getScore_0(l_bestHighScore))), this, jgetf_LOAD(RecordStoreHighScores__uget_commonStrings(this)))
                if (jexc != 0) {
    break
    }
                jm_deleteRecord_1__hI(l_recordStore, jm_getId_0(l_bestHighScore))
                if (jexc != 0) {
    break
    }
            }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_RecordStoreException))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_put_4__hSOSU(RecordStoreHighScores__uget_logUtil(this), jgetf_EXCEPTION(RecordStoreHighScores__uget_commonStrings(this)), this, jr_literal(&jls_157b38e3f1e7, "removeLowestHighScore"), l_e)
            if (jexc != 0) {
    return 0
    }
        } else if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_put_4__hSOSU(RecordStoreHighScores__uget_logUtil(this), jgetf_EXCEPTION(RecordStoreHighScores__uget_commonStrings(this)), this, jr_literal(&jls_157b38e3f1e7, "removeLowestHighScore"), l_e)
            if (jexc != 0) {
    return 0
    }
        }
        {
            var jsave_N75331 int64 = jexc
_ = jsave_N75331
            jexc = 0
            for {
                if jt(jb(l_recordStore != 0)) {
                    PreLogUtil__s_put_3__hSOS(jr_literal(&jls_e17fd0fab3a5, "Closing RecordStore"), this, jr_literal(&jls_157b38e3f1e7, "removeLowestHighScore"))
                    if (jexc != 0) {
    break
    }
                    jm_closeRecordStore_0(l_recordStore)
                    if (jexc != 0) {
    break
    }
                }
                break
            }
            if (jexc != 0 && (jr_catch(jcid_RecordStoreException))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                jm_put_4__hSOSU(RecordStoreHighScores__uget_logUtil(this), jgetf_EXCEPTION(RecordStoreHighScores__uget_commonStrings(this)), this, jr_literal(&jls_157b38e3f1e7, "removeLowestHighScore"), l_e)
                if (jexc != 0) {
    return 0
    }
            }
            if (jexc != 0) {
    return 0
    }
            if (jexc == 0) {
    jexc = jsave_N75331
    }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RecordStoreHighScores__m_load_0(this int64) int64 {
        var l_recordStore int64 = NullRecordStore__sget_NULL_RECORD_STORE()
        _ = l_recordStore
        for {
            l_recordStore = RecordStore__s_openRecordStore_2__hOZ(jm_getRecordId_1__hO(this, RecordStoreHighScores__uget_abeClientInformation(this)), 1)
            if (jexc != 0) {
    break
    }
            jm_setList_1__hO__xBasicArrayListD(this, BasicArrayListD__new_0())
            if (jexc != 0) {
    break
    }
            var l_recordEnum int64 = jm_enumerateRecords_3__hUUZ(l_recordStore, NullRecordFilter__sget_NULL_RECORD_FILTER(), NullRecordComparator__sget_NULL_RECORD_COMPARATOR(), 1)
            _ = l_recordEnum
            if (jexc != 0) {
    break
    }
            var l_recordAsBytes int64 = 0
            _ = l_recordAsBytes
            var l_byteArrayInputStream int64 = 0
            _ = l_byteArrayInputStream
            var l_inputStream int64 = 0
            _ = l_inputStream
            for jt(jm_hasNextElement_0(l_recordEnum)) {
                var l_id int64 = jm_nextRecordId_0(l_recordEnum)
                _ = l_id
                if (jexc != 0) {
    break
    }
                l_recordAsBytes = jm_getRecord_2__hOI__xRecordStore_int(RecordStoreHighScores__uget_tsUtil(this), l_recordStore, l_id)
                if (jexc != 0) {
    break
    }
                if jt(jb(l_recordAsBytes != 0)) {
                    l_byteArrayInputStream = ByteArrayInputStream__new_1(l_recordAsBytes)
                    if (jexc != 0) {
    break
    }
                    l_inputStream = DataInputStream__new_1(l_byteArrayInputStream)
                    if (jexc != 0) {
    break
    }
                    for {
                        var l_name int64 = jm_readUTF_0(l_inputStream)
                        _ = l_name
                        if (jexc != 0) {
    break
    }
                        var l_score int64 = jm_readLong_0(l_inputStream)
                        _ = l_score
                        if (jexc != 0) {
    break
    }
                        var l_newHighScore int64 = HighScore__new_4(l_id, l_name, GameInfo__sget_NONE(), l_score)
                        _ = l_newHighScore
                        if (jexc != 0) {
    break
    }
                        var l_list int64 = jm_getList_0(this)
                        _ = l_list
                        if (jexc != 0) {
    break
    }
                        var l_size int64 = jm_size_0(l_list)
                        _ = l_size
                        if (jexc != 0) {
    break
    }
                        var l_lastIndex int64 = l_size
                        _ = l_lastIndex
                        {
                            var l_index int64 = 0
                        _ = l_index
                            var jfirst_N77925 bool = true
_ = jfirst_N77925
                            for {
                                if (!jfirst_N77925) {
                                    l_index = ji(l_index + 1)
                                }
                                jfirst_N77925 = false
                                if (!jt(jb(l_index < l_size))) {
                                    break
                                }
                            var l_highScore int64 = jr_aget(jgetf_objectArray(l_list), l_index)
                            _ = l_highScore
                            if (jexc != 0) {
    break
    }
                            if jt(jb(jm_compare_2__hUU(RecordStoreHighScores__uget_recordComparatorInterface(this), jm_getAsBytes_0(l_newHighScore), jm_getAsBytes_0(l_highScore)) == RecordComparator__sget_PRECEDES())) {
                                l_lastIndex = l_index
                                break
                            }
                            }
                        }
                        if (jexc != 0) {
    break
    }
                        jm_addAt_2__hIO__xint_HighScore(l_list, l_lastIndex, l_newHighScore)
                        if (jexc != 0) {
    break
    }
                        break
                    }
                    if (jexc != 0 && (jr_catch(jcid_EOFException))) {
                        var l_e int64 = jexc
_ = l_e
                        jexc = 0
                        jm_put_4__hSOSU(RecordStoreHighScores__uget_logUtil(this), jr_literal(&jls_53e194345a59, "EOF"), this, jgetf_LOAD(RecordStoreHighScores__uget_commonStrings(this)), l_e)
                        if (jexc != 0) {
    break
    }
                        jthrow(l_e)
                        if (jexc != 0) {
    break
    }
                    }
                    if (jexc != 0) {
    break
    }
                }
            }
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_RecordStoreNotFoundException))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_put_4__hSOSU(RecordStoreHighScores__uget_logUtil(this), jr_literal(&jls_eb204e4cf91b, "No High Scores"), this, jgetf_LOAD(RecordStoreHighScores__uget_commonStrings(this)), l_e)
            if (jexc != 0) {
    return 0
    }
        } else if (jexc != 0 && (jr_catch(jcid_RecordStoreException))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_put_4__hSOSU(RecordStoreHighScores__uget_logUtil(this), jgetf_UNKNOWN(RecordStoreHighScores__uget_commonStrings(this)), this, jgetf_LOAD(RecordStoreHighScores__uget_commonStrings(this)), l_e)
            if (jexc != 0) {
    return 0
    }
        } else if (jexc != 0 && (jr_catch(jcid_IOException))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_put_4__hSOSU(RecordStoreHighScores__uget_logUtil(this), jgetf_UNKNOWN(RecordStoreHighScores__uget_commonStrings(this)), this, jgetf_LOAD(RecordStoreHighScores__uget_commonStrings(this)), l_e)
            if (jexc != 0) {
    return 0
    }
        } else if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_put_4__hSOSU(RecordStoreHighScores__uget_logUtil(this), jgetf_UNKNOWN(RecordStoreHighScores__uget_commonStrings(this)), this, jgetf_LOAD(RecordStoreHighScores__uget_commonStrings(this)), l_e)
            if (jexc != 0) {
    return 0
    }
        }
        {
            var jsave_N76894 int64 = jexc
_ = jsave_N76894
            jexc = 0
            for {
                if jt(jb(l_recordStore != 0)) {
                    PreLogUtil__s_put_3__hSOS(jr_literal(&jls_e17fd0fab3a5, "Closing RecordStore"), this, jgetf_LOAD(RecordStoreHighScores__uget_commonStrings(this)))
                    if (jexc != 0) {
    break
    }
                    jm_closeRecordStore_0(l_recordStore)
                    if (jexc != 0) {
    break
    }
                }
                break
            }
            if (jexc != 0 && (jr_catch(jcid_RecordStoreException))) {
                var l_e int64 = jexc
_ = l_e
                jexc = 0
                jm_put_4__hSOSU(RecordStoreHighScores__uget_logUtil(this), jgetf_EXCEPTION(RecordStoreHighScores__uget_commonStrings(this)), this, jgetf_LOAD(RecordStoreHighScores__uget_commonStrings(this)), l_e)
                if (jexc != 0) {
    return 0
    }
            }
            if (jexc != 0) {
    return 0
    }
            if (jexc == 0) {
    jexc = jsave_N76894
    }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func RecordStoreHighScores__m_isTooManyHighScores_0(this int64) int64 {
        if jt(jb(jt(jb(jm_getList_0(this) != 0)) && jt(jb(jm_size_0(jm_getList_0(this)) < RecordStoreHighScores__uget_MAXHIGHSCORES(this))))) {
            return 0
        } else {
            jm_putF_3__hSOS(RecordStoreHighScores__uget_logUtil(this), jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_6f7c5a017fa6, "HighScores RecordStore Max Reached: ")), RecordStoreHighScores__uget_MAXHIGHSCORES(this))), this, jr_literal(&jls_5f769184ae4b, "isTooManyHighScores"))
            if (jexc != 0) {
    return 0
    }
            return 1
        }
    return 0
    return 0
}
func RecordStoreHighScores__m_isBestScore_1__pO(this int64, p_newHighScore int64) int64 {
    var l_newHighScore int64 = p_newHighScore
    _ = l_newHighScore
        for {
            if jt(jnot(jm_isTooManyHighScores_0(this))) {
                jm_putF_3__hSOS(RecordStoreHighScores__uget_logUtil(this), jr_literal(&jls_9e64c74457e3, "Slot Available for a High Score"), this, jr_literal(&jls_5fa09b6739ad, "isBestScore"))
                if (jexc != 0) {
    break
    }
                return 1
            } else {
                var l_list int64 = jm_getList_0(this)
                _ = l_list
                if (jexc != 0) {
    break
    }
                var l_size int64 = jm_size_0(l_list)
                _ = l_size
                if (jexc != 0) {
    break
    }
                {
                    var l_index int64 = 0
                _ = l_index
                    var jfirst_N79148 bool = true
_ = jfirst_N79148
                    for {
                        if (!jfirst_N79148) {
                            l_index = ji(l_index + 1)
                        }
                        jfirst_N79148 = false
                        if (!jt(jb(l_index < l_size))) {
                            break
                        }
                    var l_highScore int64 = jr_aget(jgetf_objectArray(l_list), l_index)
                    _ = l_highScore
                    if (jexc != 0) {
    break
    }
                    if jt(jb(jm_compare_2__hUU(RecordStoreHighScores__uget_recordComparatorInterface(this), jm_getAsBytes_0(l_newHighScore), jm_getAsBytes_0(l_highScore)) == RecordComparator__sget_FOLLOWS())) {
                        jm_putF_3__hSOS(RecordStoreHighScores__uget_logUtil(this), jr_literal(&jls_0b06ab1f4408, "Obtained a High Score"), this, jr_literal(&jls_5fa09b6739ad, "isBestScore"))
                        if (jexc != 0) {
    break
    }
                        return 1
                    }
                    }
                }
                if (jexc != 0) {
    break
    }
            }
            jm_putF_3__hSOS(RecordStoreHighScores__uget_logUtil(this), jr_literal(&jls_9ef3e2bdf45e, "Not a High Score"), this, jr_literal(&jls_5fa09b6739ad, "isBestScore"))
            if (jexc != 0) {
    break
    }
            return 0
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_put_4__hSOSU(RecordStoreHighScores__uget_logUtil(this), jgetf_EXCEPTION(RecordStoreHighScores__uget_commonStrings(this)), this, jgetf_ADD(RecordStoreHighScores__uget_commonStrings(this)), l_e)
            if (jexc != 0) {
    return 0
    }
            jthrow(l_e)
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
func RecordStoreHighScores__m_toString_0(this int64) int64 {
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, HighScores__m_toString_0(this))
        if (jexc != 0) {
    return 0
    }
        var l_list int64 = jm_getList_0(this)
        _ = l_list
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jm_size_0(l_list)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N79899 bool = true
_ = jfirst_N79899
            for {
                if (!jfirst_N79899) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N79899 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            var l_highScore int64 = jr_aget(jgetf_objectArray(l_list), l_index)
            _ = l_highScore
            if (jexc != 0) {
    break
    }
            jm_append_1__hS(l_stringBuffer, jm_getScoreString_0(l_highScore))
            if (jexc != 0) {
    break
    }
            jm_append_1__hS(l_stringBuffer, jgetf_COMMA_SEP(CommonSeps__s_getInstance_0()))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}
var jls_7b0fa7baa06c int64 = 0
var jls_a98c149eeb72 int64 = 0
var jls_893a19114c49 int64 = 0
var jls_e17fd0fab3a5 int64 = 0
var jls_f6d62a8e6920 int64 = 0
var jls_9bea56cf84a4 int64 = 0
var jls_157b38e3f1e7 int64 = 0
var jls_53e194345a59 int64 = 0
var jls_eb204e4cf91b int64 = 0
var jls_6f7c5a017fa6 int64 = 0
var jls_5f769184ae4b int64 = 0
var jls_9e64c74457e3 int64 = 0
var jls_5fa09b6739ad int64 = 0
var jls_0b06ab1f4408 int64 = 0
var jls_9ef3e2bdf45e int64 = 0


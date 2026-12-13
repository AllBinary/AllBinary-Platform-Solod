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

// jclass HighScoreNamePersistanceSingleton extends Object
// jfield HighScoreNamePersistanceSingleton logUtil tsUtil commonStrings platformRecordIdUtil RECORD_ID name nameBasicArrayList
var HighScoreNamePersistanceSingleton__sinit int64 = 0
var HighScoreNamePersistanceSingleton__sv_SINGLETON int64 = 0
func HighScoreNamePersistanceSingleton__sget_SINGLETON() int64 {
    HighScoreNamePersistanceSingleton__clinit()
    return HighScoreNamePersistanceSingleton__sv_SINGLETON
    return 0
}
func HighScoreNamePersistanceSingleton__sset_SINGLETON(v int64) int64 {
    HighScoreNamePersistanceSingleton__clinit()
    HighScoreNamePersistanceSingleton__sv_SINGLETON = v
    return v
    return 0
}
func HighScoreNamePersistanceSingleton__clinit() int64 {
    if (HighScoreNamePersistanceSingleton__sinit != 0) {
        return 0
    }
    HighScoreNamePersistanceSingleton__sinit = 1
    Object__clinit()
    HighScoreNamePersistanceSingleton__sv_SINGLETON = HighScoreNamePersistanceSingleton__new_0()
    return 0
    return 0
}
func HighScoreNamePersistanceSingleton__initFields(this int64) int64 {
    HighScoreNamePersistanceSingleton__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    HighScoreNamePersistanceSingleton__uset_tsUtil(this, TsUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    HighScoreNamePersistanceSingleton__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    HighScoreNamePersistanceSingleton__uset_platformRecordIdUtil(this, PlatformRecordIdUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    HighScoreNamePersistanceSingleton__uset_RECORD_ID(this, jr_literal(&jls_a9faa1d0919c, "_SN"))
    if (jexc != 0) {
        return 0
    }
    HighScoreNamePersistanceSingleton__uset_name(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    HighScoreNamePersistanceSingleton__uset_nameBasicArrayList(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func HighScoreNamePersistanceSingleton__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return HighScoreNamePersistanceSingleton__initFields(this)
    return 0
}
func HighScoreNamePersistanceSingleton__new_0() int64 {
    HighScoreNamePersistanceSingleton__clinit()
    var this int64 = jnew(jcid_HighScoreNamePersistanceSingleton, jsize_HighScoreNamePersistanceSingleton)
    _ = this
    HighScoreNamePersistanceSingleton__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func HighScoreNamePersistanceSingleton__s_getInstance_0() int64 {
    HighScoreNamePersistanceSingleton__clinit()
        return HighScoreNamePersistanceSingleton__sget_SINGLETON()
    return 0
    return 0
}
func HighScoreNamePersistanceSingleton__m_clear_0(this int64) int64 {
        HighScoreNamePersistanceSingleton__uset_name(this, jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func HighScoreNamePersistanceSingleton__m_deleteAll_2__pOO(this int64, p_abeClientInformation int64, p_gameInfo int64) int64 {
    var l_abeClientInformation int64 = p_abeClientInformation
    _ = l_abeClientInformation
    var l_gameInfo int64 = p_gameInfo
    _ = l_gameInfo
        var l_size int64 = jm_size_0(HighScoreNamePersistanceSingleton__uget_nameBasicArrayList(this))
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N72793 bool = true
_ = jfirst_N72793
            for {
                if (!jfirst_N72793) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N72793 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            var l_integer int64 = jr_aget(jgetf_objectArray(HighScoreNamePersistanceSingleton__uget_nameBasicArrayList(this)), l_index)
            _ = l_integer
            if (jexc != 0) {
    break
    }
            jm_delete_3__hOOI__xAbeClientInformationInterface_GameInfo_int(this, l_abeClientInformation, l_gameInfo, jm_intValue_0(l_integer))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        jm_clear_0(this)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func HighScoreNamePersistanceSingleton__m_getRecordId_1__pO(this int64, p_abeClientInformation int64) int64 {
    var l_abeClientInformation int64 = p_abeClientInformation
    _ = l_abeClientInformation
        return jm_getRecordId_2__hOS__xAbeClientInformationInterface_String(HighScoreNamePersistanceSingleton__uget_platformRecordIdUtil(this), l_abeClientInformation, HighScoreNamePersistanceSingleton__uget_RECORD_ID(this))
    return 0
    return 0
}
func HighScoreNamePersistanceSingleton__m_delete_3__pOOI(this int64, p_abeClientInformation int64, p_gameInfo int64, p_deleteId int64) int64 {
    var l_abeClientInformation int64 = p_abeClientInformation
    _ = l_abeClientInformation
    var l_gameInfo int64 = p_gameInfo
    _ = l_gameInfo
    var l_deleteId int64 = p_deleteId
    _ = l_deleteId
        var l_recordStore int64 = NullRecordStore__sget_NULL_RECORD_STORE()
        _ = l_recordStore
        for {
            jm_putF_3__hSOS(HighScoreNamePersistanceSingleton__uget_logUtil(this), jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_1226d0d09757, "Deleting: ")), l_deleteId)), this, jgetf_delete(HighScoreNamePersistanceSingleton__uget_commonStrings(this)))
            if (jexc != 0) {
    break
    }
            l_recordStore = RecordStore__s_openRecordStore_2__hOZ(jm_getRecordId_1__hO__xAbeClientInformationInterface(this, l_abeClientInformation), 1)
            if (jexc != 0) {
    break
    }
            jm_deleteRecord_1__hI(l_recordStore, l_deleteId)
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jthrow(l_e)
            if (jexc != 0) {
    return 0
    }
        }
        {
            var jsave_N73241 int64 = jexc
_ = jsave_N73241
            jexc = 0
            if jt(jb(l_recordStore != 0)) {
                PreLogUtil__s_put_3__hSOS(jr_literal(&jls_e17fd0fab3a5, "Closing RecordStore"), this, jgetf_delete(HighScoreNamePersistanceSingleton__uget_commonStrings(this)))
                if (jexc != 0) {
    return 0
    }
                jm_closeRecordStore_0(l_recordStore)
                if (jexc != 0) {
    return 0
    }
            }
            if (jexc == 0) {
    jexc = jsave_N73241
    }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func HighScoreNamePersistanceSingleton__m_getIds_0(this int64) int64 {
        return HighScoreNamePersistanceSingleton__uget_nameBasicArrayList(this)
    return 0
    return 0
}
func HighScoreNamePersistanceSingleton__m_load_2__pOO(this int64, p_abeClientInformation int64, p_gameInfo int64) int64 {
    var l_abeClientInformation int64 = p_abeClientInformation
    _ = l_abeClientInformation
    var l_gameInfo int64 = p_gameInfo
    _ = l_gameInfo
        var l_recordStore int64 = NullRecordStore__sget_NULL_RECORD_STORE()
        _ = l_recordStore
        for {
            if jt(jb(HighScoreNamePersistanceSingleton__uget_name(this) == jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()))) {
                var l_LOADING_ID int64 = jr_literal(&jls_1ca46ca9cc2a, "Loading id: ")
                _ = l_LOADING_ID
                l_recordStore = RecordStore__s_openRecordStore_2__hOZ(jm_getRecordId_1__hO__xAbeClientInformationInterface(this, l_abeClientInformation), 1)
                if (jexc != 0) {
    break
    }
                var l_recordEnum int64 = jm_enumerateRecords_3__hUUZ(l_recordStore, NullRecordFilter__sget_NULL_RECORD_FILTER(), NullRecordComparator__sget_NULL_RECORD_COMPARATOR(), 1)
                _ = l_recordEnum
                if (jexc != 0) {
    break
    }
                var l_smallIntegerSingletonFactory int64 = SmallIntegerSingletonFactory__s_getInstance_0()
                _ = l_smallIntegerSingletonFactory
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
                    jm_putF_3__hSOS(HighScoreNamePersistanceSingleton__uget_logUtil(this), jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), l_LOADING_ID), l_id)), this, jgetf_LOAD(HighScoreNamePersistanceSingleton__uget_commonStrings(this)))
                    if (jexc != 0) {
    break
    }
                    l_recordAsBytes = jm_getRecord_2__hOI__xRecordStore_int(HighScoreNamePersistanceSingleton__uget_tsUtil(this), l_recordStore, l_id)
                    if (jexc != 0) {
    break
    }
                    l_byteArrayInputStream = ByteArrayInputStream__new_1(l_recordAsBytes)
                    if (jexc != 0) {
    break
    }
                    l_inputStream = DataInputStream__new_1(l_byteArrayInputStream)
                    if (jexc != 0) {
    break
    }
                    for jt(jb(jm_available_0(l_inputStream) > 0)) {
                        HighScoreNamePersistanceSingleton__uset_name(this, jm_readUTF_0(l_inputStream))
                        if (jexc != 0) {
    break
    }
                    }
                    if (jexc != 0) {
    break
    }
                    jm_add_1__hU(HighScoreNamePersistanceSingleton__uget_nameBasicArrayList(this), jm_getAt_1__hI(l_smallIntegerSingletonFactory, l_id))
                    if (jexc != 0) {
    break
    }
                }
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
            jm_save_3__hOOS__xAbeClientInformationInterface_GameInfo_String(this, l_abeClientInformation, l_gameInfo, HighScoreNamePersistanceSingleton__uget_name(this))
            if (jexc != 0) {
    return 0
    }
            jm_putF_3__hSOS(HighScoreNamePersistanceSingleton__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jgetf_EXCEPTION_LABEL(HighScoreNamePersistanceSingleton__uget_commonStrings(this))), jm_getStackTrace_1__hU(ExceptionUtil__s_getInstance_0(), l_e))), this, jgetf_LOAD(HighScoreNamePersistanceSingleton__uget_commonStrings(this)))
            if (jexc != 0) {
    return 0
    }
        }
        {
            var jsave_N73788 int64 = jexc
_ = jsave_N73788
            jexc = 0
            for {
                if jt(jb(l_recordStore != 0)) {
                    PreLogUtil__s_put_3__hSOS(jr_literal(&jls_e17fd0fab3a5, "Closing RecordStore"), this, jgetf_LOAD(HighScoreNamePersistanceSingleton__uget_commonStrings(this)))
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
                jm_put_4__hSOSU(HighScoreNamePersistanceSingleton__uget_logUtil(this), jgetf_EXCEPTION(HighScoreNamePersistanceSingleton__uget_commonStrings(this)), this, jgetf_LOAD(HighScoreNamePersistanceSingleton__uget_commonStrings(this)), l_e)
                if (jexc != 0) {
    return 0
    }
            }
            if (jexc != 0) {
    return 0
    }
            if (jexc == 0) {
    jexc = jsave_N73788
    }
        }
        if (jexc != 0) {
    return 0
    }
        return HighScoreNamePersistanceSingleton__uget_name(this)
    return 0
    return 0
}
func HighScoreNamePersistanceSingleton__m_save_3__pOOS(this int64, p_abeClientInformation int64, p_gameInfo int64, p_name int64) int64 {
    var l_abeClientInformation int64 = p_abeClientInformation
    _ = l_abeClientInformation
    var l_gameInfo int64 = p_gameInfo
    _ = l_gameInfo
    var l_name int64 = p_name
    _ = l_name
        var l_recordStore int64 = NullRecordStore__sget_NULL_RECORD_STORE()
        _ = l_recordStore
        for {
            jm_putF_3__hSOS(HighScoreNamePersistanceSingleton__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_b32f84295d4b, "Saving: ")), l_name)), this, jgetf_SAVE(HighScoreNamePersistanceSingleton__uget_commonStrings(this)))
            if (jexc != 0) {
    break
    }
            l_recordStore = RecordStore__s_openRecordStore_2__hOZ(jm_getRecordId_1__hO__xAbeClientInformationInterface(this, l_abeClientInformation), 1)
            if (jexc != 0) {
    break
    }
            var l_byteArrayOutputStream int64 = ByteArrayOutputStream__new_0()
            _ = l_byteArrayOutputStream
            if (jexc != 0) {
    break
    }
            var l_outputStream int64 = DataOutputStream__new_1(l_byteArrayOutputStream)
            _ = l_outputStream
            if (jexc != 0) {
    break
    }
            jm_writeUTF_1__hS(l_outputStream, l_name)
            if (jexc != 0) {
    break
    }
            var l_savedGameBytes int64 = jm_toByteArray_0(l_byteArrayOutputStream)
            _ = l_savedGameBytes
            if (jexc != 0) {
    break
    }
            jm_addRecord_3__hAII(l_recordStore, l_savedGameBytes, 0, jr_alen(l_savedGameBytes))
            if (jexc != 0) {
    break
    }
            HighScoreNamePersistanceSingleton__uset_name(this, l_name)
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_put_4__hSOSU(HighScoreNamePersistanceSingleton__uget_logUtil(this), jgetf_EXCEPTION(HighScoreNamePersistanceSingleton__uget_commonStrings(this)), this, jgetf_SAVE(HighScoreNamePersistanceSingleton__uget_commonStrings(this)), l_e)
            if (jexc != 0) {
    return 0
    }
        }
        {
            var jsave_N75197 int64 = jexc
_ = jsave_N75197
            jexc = 0
            for {
                if jt(jb(l_recordStore != 0)) {
                    PreLogUtil__s_put_3__hSOS(jr_literal(&jls_e17fd0fab3a5, "Closing RecordStore"), this, jgetf_SAVE(HighScoreNamePersistanceSingleton__uget_commonStrings(this)))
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
                jm_put_4__hSOSU(HighScoreNamePersistanceSingleton__uget_logUtil(this), jgetf_EXCEPTION(HighScoreNamePersistanceSingleton__uget_commonStrings(this)), this, jgetf_SAVE(HighScoreNamePersistanceSingleton__uget_commonStrings(this)), l_e)
                if (jexc != 0) {
    return 0
    }
            }
            if (jexc != 0) {
    return 0
    }
            if (jexc == 0) {
    jexc = jsave_N75197
    }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_a9faa1d0919c int64 = 0
var jls_1226d0d09757 int64 = 0
var jls_e17fd0fab3a5 int64 = 0
var jls_1ca46ca9cc2a int64 = 0
var jls_b32f84295d4b int64 = 0


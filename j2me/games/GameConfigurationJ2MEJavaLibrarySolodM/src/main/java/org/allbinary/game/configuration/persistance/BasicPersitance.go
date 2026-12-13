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
// jpackage org.allbinary.game.configuration.persistance

// jclass BasicPersitance extends Object
// jfield BasicPersitance logUtil commonStrings persistanceStrings platformRecordIdUtil recordId valueList idList
var BasicPersitance__sinit int64 = 0
func BasicPersitance__clinit() int64 {
    if (BasicPersitance__sinit != 0) {
        return 0
    }
    BasicPersitance__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func BasicPersitance__initFields(this int64) int64 {
    BasicPersitance__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    BasicPersitance__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    BasicPersitance__uset_persistanceStrings(this, PersistanceStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    BasicPersitance__uset_platformRecordIdUtil(this, PlatformRecordIdUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    BasicPersitance__uset_valueList(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    BasicPersitance__uset_idList(this, BasicArrayListD__new_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BasicPersitance__init_1(this int64, p_recordId int64) int64 {
    var l_recordId int64 = p_recordId
    _ = l_recordId
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    BasicPersitance__initFields(this)
        BasicPersitance__uset_recordId(this, l_recordId)
    return 0
    return 0
}
func BasicPersitance__new_1(p_recordId int64) int64 {
    BasicPersitance__clinit()
    var this int64 = jnew(jcid_BasicPersitance, jsize_BasicPersitance)
    _ = this
    BasicPersitance__init_1(this, p_recordId)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BasicPersitance__m_deleteRecoreStore_1__pO(this int64, p_abeClientInformation int64) int64 {
    var l_abeClientInformation int64 = p_abeClientInformation
    _ = l_abeClientInformation
        RecordStore__s_deleteRecordStore_1__hO(jm_getRecordId_1__hO__xAbeClientInformationInterface(this, l_abeClientInformation))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicPersitance__m_deleteAll_1__pO(this int64, p_abeClientInformation int64) int64 {
    var l_abeClientInformation int64 = p_abeClientInformation
    _ = l_abeClientInformation
        var l_size int64 = jm_size_0(BasicPersitance__uget_idList(this))
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N69509 bool = true
_ = jfirst_N69509
            for {
                if (!jfirst_N69509) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N69509 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            var l_integer int64 = jr_aget(jgetf_objectArray(BasicPersitance__uget_idList(this)), l_index)
            _ = l_integer
            if (jexc != 0) {
    break
    }
            jm_delete_2__hOI__xAbeClientInformationInterface_int(this, l_abeClientInformation, jm_intValue_0(l_integer))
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
func BasicPersitance__m_delete_2__pOI(this int64, p_abeClientInformation int64, p_deleteId int64) int64 {
    var l_abeClientInformation int64 = p_abeClientInformation
    _ = l_abeClientInformation
    var l_deleteId int64 = p_deleteId
    _ = l_deleteId
        var l_recordStore int64 = NullRecordStore__sget_NULL_RECORD_STORE()
        _ = l_recordStore
        for {
            jm_putF_3__hSOS(BasicPersitance__uget_logUtil(this), jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jgetf_DELETING_WITH_ID(BasicPersitance__uget_persistanceStrings(this))), l_deleteId)), this, jgetf_delete(BasicPersitance__uget_commonStrings(this)))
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
            var jsave_N69820 int64 = jexc
_ = jsave_N69820
            jexc = 0
            if jt(jb(l_recordStore != 0)) {
                PreLogUtil__s_put_3__hSOS(jgetf_CLOSING_RECORDSTORE(BasicPersitance__uget_persistanceStrings(this)), this, jgetf_delete(BasicPersitance__uget_commonStrings(this)))
                if (jexc != 0) {
    return 0
    }
                jm_closeRecordStore_0(l_recordStore)
                if (jexc != 0) {
    return 0
    }
            }
            if (jexc == 0) {
    jexc = jsave_N69820
    }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func BasicPersitance__m_getRecordId_1__pO(this int64, p_abeClientInformation int64) int64 {
    var l_abeClientInformation int64 = p_abeClientInformation
    _ = l_abeClientInformation
        return jm_getRecordId_2__hOS__xAbeClientInformationInterface_String(BasicPersitance__uget_platformRecordIdUtil(this), l_abeClientInformation, BasicPersitance__uget_recordId(this))
    return 0
    return 0
}
func BasicPersitance__m_getList_0(this int64) int64 {
        return BasicPersitance__uget_valueList(this)
    return 0
    return 0
}
func BasicPersitance__m_getIds_0(this int64) int64 {
        return BasicPersitance__uget_idList(this)
    return 0
    return 0
}
func BasicPersitance__m_clear_0(this int64) int64 {
        jm_clear_0(BasicPersitance__uget_valueList(this))
        if (jexc != 0) {
    return 0
    }
        jm_clear_0(BasicPersitance__uget_idList(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}


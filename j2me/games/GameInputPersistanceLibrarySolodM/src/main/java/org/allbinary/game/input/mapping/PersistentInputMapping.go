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
// jpackage org.allbinary.game.input.mapping

// jclass PersistentInputMapping extends Object
// jfield PersistentInputMapping logUtil commonStrings enumerationUtil inputMapping inputMappingEventListenerInterface inputPersistance inputMappingEvent
var PersistentInputMapping__sinit int64 = 0
var PersistentInputMapping__sv_instance int64 = 0
func PersistentInputMapping__sget_instance() int64 {
    PersistentInputMapping__clinit()
    return PersistentInputMapping__sv_instance
    return 0
}
func PersistentInputMapping__sset_instance(v int64) int64 {
    PersistentInputMapping__clinit()
    PersistentInputMapping__sv_instance = v
    return v
    return 0
}
func PersistentInputMapping__clinit() int64 {
    if (PersistentInputMapping__sinit != 0) {
        return 0
    }
    PersistentInputMapping__sinit = 1
    Object__clinit()
    PersistentInputMapping__sv_instance = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    return 0
    return 0
}
func PersistentInputMapping__initFields(this int64) int64 {
    PersistentInputMapping__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    PersistentInputMapping__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    PersistentInputMapping__uset_enumerationUtil(this, EnumerationUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    PersistentInputMapping__uset_inputMapping(this, InputToGameKeyMapping__new_0())
    if (jexc != 0) {
        return 0
    }
    PersistentInputMapping__uset_inputMappingEventListenerInterface(this, NullInputMappingEventListener__sget_NULL_INPUT_MAPPING_EVENT_LISTENER())
    if (jexc != 0) {
        return 0
    }
    PersistentInputMapping__uset_inputMappingEvent(this, InputMappingEvent__new_1(this))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func PersistentInputMapping__s_getNullInstance_0() int64 {
    PersistentInputMapping__clinit()
        if jt(jb(PersistentInputMapping__sget_instance() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))) {
            PersistentInputMapping__sset_instance(PersistentInputMapping__new_1(jgetf_SAVED_INPUT_CONFIGURATION_RECORD_ID(GamePersistanceStrings__s_getInstance_0())))
            if (jexc != 0) {
    return 0
    }
        }
        return PersistentInputMapping__sget_instance()
    return 0
    return 0
}
func PersistentInputMapping__init_1(this int64, p_name int64) int64 {
    var l_name int64 = p_name
    _ = l_name
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    PersistentInputMapping__initFields(this)
        PersistentInputMapping__uset_inputPersistance(this, InputPersistance__new_1(l_name))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func PersistentInputMapping__new_1(p_name int64) int64 {
    PersistentInputMapping__clinit()
    var this int64 = jnew(jcid_PersistentInputMapping, jsize_PersistentInputMapping)
    _ = this
    PersistentInputMapping__init_1(this, p_name)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PersistentInputMapping__m_getTotalMapped_0(this int64) int64 {
        return jm_size_0(jm_getHashtable_0(jm_getInputMapping_0(this)))
    return 0
    return 0
}
func PersistentInputMapping__m_isDefaultNew_0(this int64) int64 {
        return 0
    return 0
    return 0
}
func PersistentInputMapping__m_getDefault_0(this int64) int64 {
        return InputToGameKeyMapping__s_getNullInstance_0()
    return 0
    return 0
}
func PersistentInputMapping__m_setDefault_1__pO(this int64, p_abeClientInformation int64) int64 {
    var l_abeClientInformation int64 = p_abeClientInformation
    _ = l_abeClientInformation
        jm_removeAll_0(jm_getInputMapping_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_addMapping_1__hO(jm_getInputMapping_0(this), jm_getDefault_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_save_1__hO__xAbeClientInformationInterface(this, l_abeClientInformation)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func PersistentInputMapping__m_update_1__pO(this int64, p_abeClientInformation int64) int64 {
    var l_abeClientInformation int64 = p_abeClientInformation
    _ = l_abeClientInformation
        jm_deleteAll_1__hO__xAbeClientInformationInterface(PersistentInputMapping__uget_inputPersistance(this), l_abeClientInformation)
        if (jexc != 0) {
    return 0
    }
        jm_save_1__hO__xAbeClientInformationInterface(this, l_abeClientInformation)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func PersistentInputMapping__m_save_1__pO(this int64, p_abeClientInformation int64) int64 {
    var l_abeClientInformation int64 = p_abeClientInformation
    _ = l_abeClientInformation
        jm_save_2__hOU(PersistentInputMapping__uget_inputPersistance(this), l_abeClientInformation, jm_getHashtable_0(jm_getInputMapping_0(this)))
        if (jexc != 0) {
    return 0
    }
        jm_setInputToGameKeyMapping_1__hO(PersistentInputMapping__uget_inputMappingEvent(this), jm_getInputMapping_0(this))
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jm_getInputMappingEventListenerInterface_0(this) != 0)) {
            jm_onInputMappingEvent_1__hO(jm_getInputMappingEventListenerInterface_0(this), PersistentInputMapping__uget_inputMappingEvent(this))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func PersistentInputMapping__m_init_1__pO(this int64, p_abeClientInformation int64) int64 {
    var l_abeClientInformation int64 = p_abeClientInformation
    _ = l_abeClientInformation
        jm_putF_3__hSOS(PersistentInputMapping__uget_logUtil(this), jgetf_START(PersistentInputMapping__uget_commonStrings(this)), this, jgetf_INIT(PersistentInputMapping__uget_commonStrings(this)))
        if (jexc != 0) {
    return 0
    }
        for {
            jm_loadAll_1__hO__xAbeClientInformationInterface(PersistentInputMapping__uget_inputPersistance(this), l_abeClientInformation)
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            PreLogUtil__s_putOE_4__hSOSU(jgetf_EXCEPTION(PersistentInputMapping__uget_commonStrings(this)), this, jgetf_INIT(PersistentInputMapping__uget_commonStrings(this)), l_e)
            if (jexc != 0) {
    return 0
    }
            jm_deleteRecoreStore_1__hO__xAbeClientInformationInterface(PersistentInputMapping__uget_inputPersistance(this), l_abeClientInformation)
            if (jexc != 0) {
    return 0
    }
            jm_setDefault_1__hO__xAbeClientInformationInterface(this, l_abeClientInformation)
            if (jexc != 0) {
    return 0
    }
            jm_loadAll_1__hO__xAbeClientInformationInterface(PersistentInputMapping__uget_inputPersistance(this), l_abeClientInformation)
            if (jexc != 0) {
    return 0
    }
        }
        if (jexc != 0) {
    return 0
    }
        var l_list int64 = jm_getList_0(PersistentInputMapping__uget_inputPersistance(this))
        _ = l_list
        if (jexc != 0) {
    return 0
    }
        var l_totalMappedTo int64 = 0
        _ = l_totalMappedTo
        var l_size int64 = jm_size_0(l_list)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        var l_hashtable int64 = 0
        _ = l_hashtable
        var l_enumeration int64 = 0
        _ = l_enumeration
        var l_mappedToInput int64 = 0
        _ = l_mappedToInput
        var l_gameActionInput int64 = 0
        _ = l_gameActionInput
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N72094 bool = true
_ = jfirst_N72094
            for {
                if (!jfirst_N72094) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N72094 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_hashtable = jr_aget(jgetf_objectArray(l_list), l_index)
            if (jexc != 0) {
    break
    }
            l_enumeration = jm_keys_0(l_hashtable)
            if (jexc != 0) {
    break
    }
            for jt(jm_hasMoreElements_1__hO__xEnumeration(PersistentInputMapping__uget_enumerationUtil(this), l_enumeration)) {
                l_mappedToInput = jm_nextElement_1__hO__xEnumeration(PersistentInputMapping__uget_enumerationUtil(this), l_enumeration)
                if (jexc != 0) {
    break
    }
                l_gameActionInput = jm_get_1__hO__xInput(l_hashtable, l_mappedToInput)
                if (jexc != 0) {
    break
    }
                l_totalMappedTo = ji(l_totalMappedTo + 1)
                jm_add_2__hOO__xInput_Input(jm_getInputMapping_0(this), l_gameActionInput, l_mappedToInput)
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
    return 0
    }
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_ae4224ec3344, "End - Total Loaded Keys Mapped: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_getTotalMapped_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_61b738b17322, " to: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, l_totalMappedTo)
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(PersistentInputMapping__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_INIT(PersistentInputMapping__uget_commonStrings(this)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func PersistentInputMapping__m_setInputMappingEventListenerInterface_1__pO(this int64, p_inputMappingEventListenerInterface int64) int64 {
    var l_inputMappingEventListenerInterface int64 = p_inputMappingEventListenerInterface
    _ = l_inputMappingEventListenerInterface
        PersistentInputMapping__uset_inputMappingEventListenerInterface(this, l_inputMappingEventListenerInterface)
    return 0
    return 0
}
func PersistentInputMapping__m_getInputMappingEventListenerInterface_0(this int64) int64 {
        return PersistentInputMapping__uget_inputMappingEventListenerInterface(this)
    return 0
    return 0
}
func PersistentInputMapping__m_getInputMapping_0(this int64) int64 {
        return PersistentInputMapping__uget_inputMapping(this)
    return 0
    return 0
}
func PersistentInputMapping__m_isDelete_1__pO(this int64, p_input int64) int64 {
    var l_input int64 = p_input
    _ = l_input
        jthrow(Exception__new_1(jgetf_NOT_IMPLEMENTED(PersistentInputMapping__uget_commonStrings(this))))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func PersistentInputMapping__m_isSystemInput_1__pO(this int64, p_input int64) int64 {
    var l_input int64 = p_input
    _ = l_input
        jthrow(Exception__new_1(jgetf_NOT_IMPLEMENTED(PersistentInputMapping__uget_commonStrings(this))))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_ae4224ec3344 int64 = 0
var jls_61b738b17322 int64 = 0


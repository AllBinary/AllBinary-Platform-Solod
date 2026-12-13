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
// jpackage org.allbinary.game.configuration.feature

// jclass GameFeatureUtil extends Object
// jfield GameFeatureUtil logUtil tsUtil enumerationUtil ON_GAME_FEATURE_CHANGE GAME_FEATURE_CHANGED
var GameFeatureUtil__sinit int64 = 0
var GameFeatureUtil__sv_instance int64 = 0
func GameFeatureUtil__sget_instance() int64 {
    GameFeatureUtil__clinit()
    return GameFeatureUtil__sv_instance
    return 0
}
func GameFeatureUtil__sset_instance(v int64) int64 {
    GameFeatureUtil__clinit()
    GameFeatureUtil__sv_instance = v
    return v
    return 0
}
func GameFeatureUtil__clinit() int64 {
    if (GameFeatureUtil__sinit != 0) {
        return 0
    }
    GameFeatureUtil__sinit = 1
    Object__clinit()
    GameFeatureUtil__sv_instance = GameFeatureUtil__new_0()
    return 0
    return 0
}
func GameFeatureUtil__initFields(this int64) int64 {
    GameFeatureUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    GameFeatureUtil__uset_tsUtil(this, TsUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    GameFeatureUtil__uset_enumerationUtil(this, EnumerationUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    GameFeatureUtil__uset_ON_GAME_FEATURE_CHANGE(this, jr_literal(&jls_b13e78ef1128, "onGameFeatureChange"))
    if (jexc != 0) {
        return 0
    }
    GameFeatureUtil__uset_GAME_FEATURE_CHANGED(this, jr_literal(&jls_2b52739236c4, "Game Feature Changed: "))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GameFeatureUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return GameFeatureUtil__initFields(this)
    return 0
}
func GameFeatureUtil__new_0() int64 {
    GameFeatureUtil__clinit()
    var this int64 = jnew(jcid_GameFeatureUtil, jsize_GameFeatureUtil)
    _ = this
    GameFeatureUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GameFeatureUtil__s_getInstance_0() int64 {
    GameFeatureUtil__clinit()
        return GameFeatureUtil__sget_instance()
    return 0
    return 0
}
func GameFeatureUtil__m_setDefault_1__pO(this int64, p_choiceGroup int64) int64 {
    var l_choiceGroup int64 = p_choiceGroup
    _ = l_choiceGroup
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        var l_METHOD_NAME int64 = jr_literal(&jls_c69910f8b8f6, "setDefault")
        _ = l_METHOD_NAME
        var l_SELECTED_ARRAY_RETURN int64 = jr_literal(&jls_5126d21b1ae6, "selectedArray_return[")
        _ = l_SELECTED_ARRAY_RETURN
        var l_SELECTED_SEP int64 = jr_literal(&jls_d2355dbafa1a, "] = ")
        _ = l_SELECTED_SEP
        var l_selectedArray_return int64 = jr_newArray(jm_size_0(l_choiceGroup))
        _ = l_selectedArray_return
        if (jexc != 0) {
    return 0
    }
        var l_total int64 = jm_getSelectedFlags_1__hA(l_choiceGroup, l_selectedArray_return)
        _ = l_total
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_b38e7481cc13, "Multiple Total Choices: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, l_total)
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(GameFeatureUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, l_METHOD_NAME)
        if (jexc != 0) {
    return 0
    }
        var l_features int64 = Features__s_getInstance_0()
        _ = l_features
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N75258 bool = true
_ = jfirst_N75258
            for {
                if (!jfirst_N75258) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N75258 = false
                if (!jt(jb(l_index < jr_alen(l_selectedArray_return)))) {
                    break
                }
            var l_isSelected int64 = jr_aget(l_selectedArray_return, l_index)
            _ = l_isSelected
            if (jexc != 0) {
    break
    }
            jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
            if (jexc != 0) {
    break
    }
            jm_append_1__hS(l_stringBuffer, l_SELECTED_ARRAY_RETURN)
            if (jexc != 0) {
    break
    }
            jm_appendint_1__hI(l_stringBuffer, l_index)
            if (jexc != 0) {
    break
    }
            jm_append_1__hS(l_stringBuffer, l_SELECTED_SEP)
            if (jexc != 0) {
    break
    }
            jm_appendboolean_1__hZ(l_stringBuffer, l_isSelected)
            if (jexc != 0) {
    break
    }
            jm_putF_3__hSOS(GameFeatureUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, l_METHOD_NAME)
            if (jexc != 0) {
    break
    }
            var l_selectedChoiceLabel int64 = jm_getString_1__hI(l_choiceGroup, l_index)
            _ = l_selectedChoiceLabel
            if (jexc != 0) {
    break
    }
            var l_gameFeature int64 = Feature__s_getInstance_1__hS(l_selectedChoiceLabel)
            _ = l_gameFeature
            if (jexc != 0) {
    break
    }
            if jt(jm_isDefault_1__hO__xFeature(l_features, l_gameFeature)) {
                jm_add_1__hO__xFeature(l_features, l_gameFeature)
                if (jexc != 0) {
    break
    }
                jm_setSelectedIndex_2__hIZ(l_choiceGroup, l_index, 1)
                if (jexc != 0) {
    break
    }
            } else {
                jm_remove_1__hO__xFeature(l_features, l_gameFeature)
                if (jexc != 0) {
    break
    }
                jm_setSelectedIndex_2__hIZ(l_choiceGroup, l_index, 0)
                if (jexc != 0) {
    break
    }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameFeatureUtil__m_updateMultiple_1__pO(this int64, p_choiceGroup int64) int64 {
    var l_choiceGroup int64 = p_choiceGroup
    _ = l_choiceGroup
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        var l_METHOD_NAME int64 = jr_literal(&jls_33fa47104e5c, "updateMultiple")
        _ = l_METHOD_NAME
        var l_SELECTED_ARRAY_RETURN int64 = jr_literal(&jls_5126d21b1ae6, "selectedArray_return[")
        _ = l_SELECTED_ARRAY_RETURN
        var l_SELECTED_SEP int64 = jr_literal(&jls_d2355dbafa1a, "] = ")
        _ = l_SELECTED_SEP
        var l_selectedArray_return int64 = jr_newArray(jm_size_0(l_choiceGroup))
        _ = l_selectedArray_return
        if (jexc != 0) {
    return 0
    }
        var l_total int64 = jm_getSelectedFlags_1__hA(l_choiceGroup, l_selectedArray_return)
        _ = l_total
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_b38e7481cc13, "Multiple Total Choices: "))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, l_total)
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(GameFeatureUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, l_METHOD_NAME)
        if (jexc != 0) {
    return 0
    }
        var l_features int64 = Features__s_getInstance_0()
        _ = l_features
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N76360 bool = true
_ = jfirst_N76360
            for {
                if (!jfirst_N76360) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N76360 = false
                if (!jt(jb(l_index < jr_alen(l_selectedArray_return)))) {
                    break
                }
            var l_isSelected int64 = jr_aget(l_selectedArray_return, l_index)
            _ = l_isSelected
            if (jexc != 0) {
    break
    }
            jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
            if (jexc != 0) {
    break
    }
            jm_append_1__hS(l_stringBuffer, l_SELECTED_ARRAY_RETURN)
            if (jexc != 0) {
    break
    }
            jm_appendint_1__hI(l_stringBuffer, l_index)
            if (jexc != 0) {
    break
    }
            jm_append_1__hS(l_stringBuffer, l_SELECTED_SEP)
            if (jexc != 0) {
    break
    }
            jm_appendboolean_1__hZ(l_stringBuffer, l_isSelected)
            if (jexc != 0) {
    break
    }
            jm_putF_3__hSOS(GameFeatureUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, l_METHOD_NAME)
            if (jexc != 0) {
    break
    }
            var l_selectedChoiceLabel int64 = jm_getString_1__hI(l_choiceGroup, l_index)
            _ = l_selectedChoiceLabel
            if (jexc != 0) {
    break
    }
            var l_gameFeature int64 = Feature__s_getInstance_1__hS(l_selectedChoiceLabel)
            _ = l_gameFeature
            if (jexc != 0) {
    break
    }
            if jt(jb(jt(jnot(l_isSelected)) && jt(jm_isFeature_1__hO__xFeature(l_features, l_gameFeature)))) {
                jm_remove_1__hO__xFeature(l_features, l_gameFeature)
                if (jexc != 0) {
    break
    }
            } else if jt(jb(jt(l_isSelected) && jt(jnot(jm_isFeature_1__hO__xFeature(l_features, l_gameFeature))))) {
                jm_add_1__hO__xFeature(l_features, l_gameFeature)
                if (jexc != 0) {
    break
    }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameFeatureUtil__m_updateExclusiveForChoiceGroup_1__pO(this int64, p_choiceGroup int64) int64 {
    var l_choiceGroup int64 = p_choiceGroup
    _ = l_choiceGroup
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        var l_METHOD_NAME int64 = jr_literal(&jls_fc2cdcb394a5, "updateExclusive")
        _ = l_METHOD_NAME
        var l_SELECTED_ARRAY_RETURN int64 = jr_literal(&jls_5126d21b1ae6, "selectedArray_return[")
        _ = l_SELECTED_ARRAY_RETURN
        var l_SELECTED_SEP int64 = jr_literal(&jls_d2355dbafa1a, "] = ")
        _ = l_SELECTED_SEP
        var l_selectedArray_return int64 = jr_newArray(jm_size_0(l_choiceGroup))
        _ = l_selectedArray_return
        if (jexc != 0) {
    return 0
    }
        var l_total int64 = jm_getSelectedFlags_1__hA(l_choiceGroup, l_selectedArray_return)
        _ = l_total
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jr_literal(&jls_5a5b3dc228d0, "Exclusive Total Choices: 1=="))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, l_total)
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(GameFeatureUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, l_METHOD_NAME)
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N77416 bool = true
_ = jfirst_N77416
            for {
                if (!jfirst_N77416) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N77416 = false
                if (!jt(jb(l_index < jr_alen(l_selectedArray_return)))) {
                    break
                }
            var l_isSelected int64 = jr_aget(l_selectedArray_return, l_index)
            _ = l_isSelected
            if (jexc != 0) {
    break
    }
            jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
            if (jexc != 0) {
    break
    }
            jm_append_1__hS(l_stringBuffer, l_SELECTED_ARRAY_RETURN)
            if (jexc != 0) {
    break
    }
            jm_appendint_1__hI(l_stringBuffer, l_index)
            if (jexc != 0) {
    break
    }
            jm_append_1__hS(l_stringBuffer, l_SELECTED_SEP)
            if (jexc != 0) {
    break
    }
            jm_appendboolean_1__hZ(l_stringBuffer, l_isSelected)
            if (jexc != 0) {
    break
    }
            jm_putF_3__hSOS(GameFeatureUtil__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, l_METHOD_NAME)
            if (jexc != 0) {
    break
    }
            if jt(l_isSelected) {
                var l_selectedChoiceLabel int64 = jm_getString_1__hI(l_choiceGroup, l_index)
                _ = l_selectedChoiceLabel
                if (jexc != 0) {
    break
    }
                jm_updateExclusive_1__hS(this, l_selectedChoiceLabel)
                if (jexc != 0) {
    break
    }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameFeatureUtil__m_isExclusive_1__pS(this int64, p_itemLabel int64) int64 {
    var l_itemLabel int64 = p_itemLabel
    _ = l_itemLabel
        var l_enumeration int64 = jm_keys_0(jm_get_0(GameFeatureChoiceGroups__s_getExclusiveInstance_0()))
        _ = l_enumeration
        if (jexc != 0) {
    return 0
    }
        var l_name int64 = 0
        _ = l_name
        for jt(jm_hasMoreElements_1__hO__xEnumeration(GameFeatureUtil__uget_enumerationUtil(this), l_enumeration)) {
            l_name = jm_nextElement_1__hO__xEnumeration(GameFeatureUtil__uget_enumerationUtil(this), l_enumeration)
            if (jexc != 0) {
    break
    }
            if jt(jb(jm_compareTo_2__hSS(GameFeatureUtil__uget_tsUtil(this), l_itemLabel, l_name) == 0)) {
                return 1
            }
        }
        if (jexc != 0) {
    return 0
    }
        return 0
    return 0
    return 0
}
func GameFeatureUtil__m_updateExclusive_1__pS(this int64, p_selectedChoiceLabel int64) int64 {
    var l_selectedChoiceLabel int64 = p_selectedChoiceLabel
    _ = l_selectedChoiceLabel
        jm_putF_3__hSOS(GameFeatureUtil__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jgetf_ITEM_LABEL(CommonLabels__s_getInstance_0())), l_selectedChoiceLabel)), this, jr_literal(&jls_fc2cdcb394a5, "updateExclusive"))
        if (jexc != 0) {
    return 0
    }
        var l_gameFeature int64 = Feature__s_getInstance_1__hS(l_selectedChoiceLabel)
        _ = l_gameFeature
        if (jexc != 0) {
    return 0
    }
        var l_hashtable int64 = jm_get_0(GameFeatureChoiceGroups__s_getExclusiveInstance_0())
        _ = l_hashtable
        if (jexc != 0) {
    return 0
    }
        var l_objectArray int64 = jm_getKeysAsArray_1__hO__xABHashtable(HashtableUtil__s_getInstance_0(), l_hashtable)
        _ = l_objectArray
        if (jexc != 0) {
    return 0
    }
        var l_basicArrayList int64 = 0
        _ = l_basicArrayList
        var l_anyType int64 = 0
        _ = l_anyType
        var l_size int64 = jr_alen(l_objectArray)
        _ = l_size
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N78641 bool = true
_ = jfirst_N78641
            for {
                if (!jfirst_N78641) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N78641 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_anyType = jr_aget(l_objectArray, l_index)
            if (jexc != 0) {
    break
    }
            l_basicArrayList = jm_get_1__hO__xAny(l_hashtable, l_anyType)
            if (jexc != 0) {
    break
    }
            jm_updateExclusiveList_2__hOO__xFeature_BasicArrayList(this, l_gameFeature, l_basicArrayList)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func GameFeatureUtil__m_updateExclusiveList_2__pOO(this int64, p_gameFeature int64, p_list int64) int64 {
    var l_gameFeature int64 = p_gameFeature
    _ = l_gameFeature
    var l_list int64 = p_list
    _ = l_list
        if jt(jm_contains_1__hO__xFeature(l_list, l_gameFeature)) {
            var l_features int64 = Features__s_getInstance_0()
            _ = l_features
            if (jexc != 0) {
    return 0
    }
            var l_addIndex int64 = jm_indexOf_1__hO__xFeature(l_list, l_gameFeature)
            _ = l_addIndex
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
                var jfirst_N79084 bool = true
_ = jfirst_N79084
                for {
                    if (!jfirst_N79084) {
                        l_index = ji(l_index + 1)
                    }
                    jfirst_N79084 = false
                    if (!jt(jb(l_index < l_size))) {
                        break
                    }
                if jt(jb(l_addIndex != l_index)) {
                    jm_remove_1__hO__xFeature(l_features, jr_aget(jgetf_objectArray(l_list), l_index))
                    if (jexc != 0) {
    break
    }
                } else {
                    jm_add_1__hO__xFeature(l_features, jr_aget(jgetf_objectArray(l_list), l_index))
                    if (jexc != 0) {
    break
    }
                }
                }
            }
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
var jls_b13e78ef1128 int64 = 0
var jls_2b52739236c4 int64 = 0
var jls_c69910f8b8f6 int64 = 0
var jls_5126d21b1ae6 int64 = 0
var jls_d2355dbafa1a int64 = 0
var jls_b38e7481cc13 int64 = 0
var jls_33fa47104e5c int64 = 0
var jls_fc2cdcb394a5 int64 = 0
var jls_5a5b3dc228d0 int64 = 0


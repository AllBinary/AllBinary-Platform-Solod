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

// jclass InputToGameKeyMapping extends InputMapping
// jfield InputToGameKeyMapping gameKeyFactory mappedGameKeys platformToGameKeyMapping negativePlatformToGameKeyMapping
var InputToGameKeyMapping__sinit int64 = 0
var InputToGameKeyMapping__sv_instance int64 = 0
func InputToGameKeyMapping__sget_instance() int64 {
    InputToGameKeyMapping__clinit()
    return InputToGameKeyMapping__sv_instance
    return 0
}
func InputToGameKeyMapping__sset_instance(v int64) int64 {
    InputToGameKeyMapping__clinit()
    InputToGameKeyMapping__sv_instance = v
    return v
    return 0
}
func InputToGameKeyMapping__clinit() int64 {
    if (InputToGameKeyMapping__sinit != 0) {
        return 0
    }
    InputToGameKeyMapping__sinit = 1
    InputMapping__clinit()
    InputToGameKeyMapping__sv_instance = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    return 0
    return 0
}
func InputToGameKeyMapping__initFields(this int64) int64 {
    InputToGameKeyMapping__uset_gameKeyFactory(this, GameKeyFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    InputToGameKeyMapping__uset_mappedGameKeys(this, jr_aput(jr_aput(jr_aput(jr_aput(jr_newArray(4), 0, jgetf_UP(InputToGameKeyMapping__uget_gameKeyFactory(this))), 1, jgetf_DOWN(InputToGameKeyMapping__uget_gameKeyFactory(this))), 2, jgetf_LEFT(InputToGameKeyMapping__uget_gameKeyFactory(this))), 3, jgetf_RIGHT(InputToGameKeyMapping__uget_gameKeyFactory(this))))
    if (jexc != 0) {
        return 0
    }
    InputToGameKeyMapping__uset_platformToGameKeyMapping(this, jr_newArray(jgetf_MAX(InputFactory__s_getInstance_0())))
    if (jexc != 0) {
        return 0
    }
    InputToGameKeyMapping__uset_negativePlatformToGameKeyMapping(this, jr_newArray(0))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func InputToGameKeyMapping__s_getNullInstance_0() int64 {
    InputToGameKeyMapping__clinit()
        if jt(jb(InputToGameKeyMapping__sget_instance() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))) {
            InputToGameKeyMapping__sset_instance(InputToGameKeyMapping__new_0())
            if (jexc != 0) {
    return 0
    }
        }
        return InputToGameKeyMapping__sget_instance()
    return 0
    return 0
}
func InputToGameKeyMapping__init_0(this int64) int64 {
    InputMapping__init_0(this)
    if (jexc != 0) {
        return 0
    }
    InputToGameKeyMapping__initFields(this)
        jm_putF_3__hSOS(InputToGameKeyMapping__uget_logUtil(this), jgetf_START(InputToGameKeyMapping__uget_commonStrings(this)), this, jgetf_CONSTRUCTOR(InputToGameKeyMapping__uget_commonStrings(this)))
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
func InputToGameKeyMapping__new_0() int64 {
    InputToGameKeyMapping__clinit()
    var this int64 = jnew(jcid_InputToGameKeyMapping, jsize_InputToGameKeyMapping)
    _ = this
    InputToGameKeyMapping__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func InputToGameKeyMapping__m_clear_0(this int64) int64 {
        {
            var l_index int64 = ji(jr_alen(InputToGameKeyMapping__uget_platformToGameKeyMapping(this)) - 1)
        _ = l_index
            var jfirst_N75509 bool = true
_ = jfirst_N75509
            for {
                if (!jfirst_N75509) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N75509 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            jr_aset(InputToGameKeyMapping__uget_platformToGameKeyMapping(this), l_index, jgetf_NONE(InputToGameKeyMapping__uget_gameKeyFactory(this)))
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
func InputToGameKeyMapping__m_removeAll_0(this int64) int64 {
        InputMapping__m_removeAll_0(this)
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
func InputToGameKeyMapping__m_addMapping_1__pO(this int64, p_inputToGameKeyMapping int64) int64 {
    var l_inputToGameKeyMapping int64 = p_inputToGameKeyMapping
    _ = l_inputToGameKeyMapping
        {
            var l_index int64 = ji(jm_getMaxMappable_0(l_inputToGameKeyMapping) - 1)
        _ = l_index
            var jfirst_N75745 bool = true
_ = jfirst_N75745
            for {
                if (!jfirst_N75745) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N75745 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            var l_input int64 = jm_getInstance_1__hI(l_inputToGameKeyMapping, l_index)
            _ = l_input
            if (jexc != 0) {
    break
    }
            if jt(jb(l_input != jgetf_NONE(InputToGameKeyMapping__uget_gameKeyFactory(this)))) {
                jm_addAll_2__hOU(this, l_input, jm_getMappedInput_1__hO__xInput(l_inputToGameKeyMapping, l_input))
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
func InputToGameKeyMapping__m_addAll_2__pOO(this int64, p_input int64, p_list int64) int64 {
    var l_input int64 = p_input
    _ = l_input
    var l_list int64 = p_list
    _ = l_list
        {
            var l_index int64 = ji(jm_size_0(l_list) - 1)
        _ = l_index
            var jfirst_N76064 bool = true
_ = jfirst_N76064
            for {
                if (!jfirst_N76064) {
                    l_index = ji(l_index - 1)
                }
                jfirst_N76064 = false
                if (!jt(jb(l_index >= 0))) {
                    break
                }
            var l_mappedToInput int64 = jr_aget(jgetf_objectArray(l_list), l_index)
            _ = l_mappedToInput
            if (jexc != 0) {
    break
    }
            jm_add_2__hOO__xInput_Input(this, l_input, l_mappedToInput)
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
func InputToGameKeyMapping__m_add_2__pOO(this int64, p_input int64, p_mappedToInput int64) int64 {
    var l_input int64 = p_input
    _ = l_input
    var l_mappedToInput int64 = p_mappedToInput
    _ = l_mappedToInput
        InputMapping__m_add_2__hOO__xInput_Input(this, l_input, l_mappedToInput)
        if (jexc != 0) {
    return 0
    }
        jm_set_2__hOO__xInput_Input(this, l_input, l_mappedToInput)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func InputToGameKeyMapping__m_remove_2__pOO(this int64, p_input int64, p_mappedToInput int64) int64 {
    var l_input int64 = p_input
    _ = l_input
    var l_mappedToInput int64 = p_mappedToInput
    _ = l_mappedToInput
        jm_putF_3__hSOS(InputToGameKeyMapping__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jgetf_START_LABEL(CommonLabels__s_getInstance_0())), jm_toString_1__hO__xInput(StringUtil__s_getInstance_0(), l_input)), jr_literal(&jls_5c988ffb167b, " == ")), jm_toString_1__hO__xInput(StringUtil__s_getInstance_0(), l_mappedToInput))), this, jr_literal(&jls_fda513bb8cdb, "InputToGameKeyMapping::remove"))
        if (jexc != 0) {
    return 0
    }
        InputMapping__m_remove_2__hOO__xInput_Input(this, l_input, l_mappedToInput)
        if (jexc != 0) {
    return 0
    }
        jm_set_2__hOU(this, l_input, jgetf_NONE(InputToGameKeyMapping__uget_gameKeyFactory(this)))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func InputToGameKeyMapping__m_set_2__pOO(this int64, p_input int64, p_mappedToInput int64) int64 {
    var l_input int64 = p_input
    _ = l_input
    var l_mappedToInput int64 = p_mappedToInput
    _ = l_mappedToInput
        var l_id int64 = jm_getId_0(l_mappedToInput)
        _ = l_id
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jt(jb(l_id >= 0)) && jt(jb(l_id < jr_alen(InputToGameKeyMapping__uget_platformToGameKeyMapping(this)))))) {
            jr_aset(InputToGameKeyMapping__uget_platformToGameKeyMapping(this), l_id, l_input)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func InputToGameKeyMapping__m_getMaxMappable_0(this int64) int64 {
        return jr_alen(InputToGameKeyMapping__uget_platformToGameKeyMapping(this))
    return 0
    return 0
}
func InputToGameKeyMapping__m_getReverseInstance_1__pI(this int64, p_id int64) int64 {
    var l_id int64 = p_id
    _ = l_id
        var l_list int64 = BasicArrayListD__new_0()
        _ = l_list
        if (jexc != 0) {
    return 0
    }
        var l_inputFactory int64 = InputFactory__s_getInstance_0()
        _ = l_inputFactory
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N77178 bool = true
_ = jfirst_N77178
            for {
                if (!jfirst_N77178) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N77178 = false
                if (!jt(jb(l_index < jr_alen(InputToGameKeyMapping__uget_platformToGameKeyMapping(this))))) {
                    break
                }
            if jt(jb(jm_getId_0(jr_aget(InputToGameKeyMapping__uget_platformToGameKeyMapping(this), l_index)) == l_id)) {
                var l_input int64 = jm_getInstanceById_1__hI(l_inputFactory, l_index)
                _ = l_input
                if (jexc != 0) {
    break
    }
                if jt(jb(l_input != 0)) {
                    jm_add_1__hO__xInput(l_list, l_input)
                    if (jexc != 0) {
    break
    }
                }
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return l_list
    return 0
    return 0
}
func InputToGameKeyMapping__m_initGameKey_2__pOO(this int64, p_canvas int64, p_gameKey int64) int64 {
    var l_canvas int64 = p_canvas
    _ = l_canvas
    var l_gameKey int64 = p_gameKey
    _ = l_gameKey
        var l_key int64 = jm_getKeyCode_1__hI(l_canvas, jm_getId_0(l_gameKey))
        _ = l_key
        if (jexc != 0) {
    return 0
    }
        if jt(jb(jt(jb(l_key < 0)) && jt(jb(ji(0 - l_key) < jr_alen(InputToGameKeyMapping__uget_negativePlatformToGameKeyMapping(this)))))) {
            jr_aset(InputToGameKeyMapping__uget_negativePlatformToGameKeyMapping(this), ji(0 - l_key), l_gameKey)
            if (jexc != 0) {
    return 0
    }
        } else if jt(jb(l_key > 0)) {
            if jt(jb(jr_aget(InputToGameKeyMapping__uget_platformToGameKeyMapping(this), l_key) == jgetf_NONE(InputToGameKeyMapping__uget_gameKeyFactory(this)))) {
                jr_aset(InputToGameKeyMapping__uget_platformToGameKeyMapping(this), l_key, l_gameKey)
                if (jexc != 0) {
    return 0
    }
            }
        } else {
            PreLogUtil__s_putOE_4__hSOSO(jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(jm_append_1__hS(StringMaker__new_0(), jm_toString_0(l_gameKey)), jgetf_COLON_SEP(CommonSeps__s_getInstance_0())), l_key)), this, jgetf_INIT(InputToGameKeyMapping__uget_commonStrings(this)), Exception__new_0())
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func InputToGameKeyMapping__m_getSmallestCanvasGameKeyCode_1__pO(this int64, p_canvas int64) int64 {
    var l_canvas int64 = p_canvas
    _ = l_canvas
        var l_nextKey int64 = 0
        _ = l_nextKey
        var l_smallestKey int64 = 0
        _ = l_smallestKey
        {
            var l_index int64 = jr_alen(InputToGameKeyMapping__uget_mappedGameKeys(this))
        _ = l_index
            var jfirst_N78087 bool = true
_ = jfirst_N78087
            for {
                jfirst_N78087 = false
                if (!jt(jb(jr_predec(&l_index) >= 0))) {
                    break
                }
            l_nextKey = jm_getKeyCode_1__hI(l_canvas, jm_getId_0(jr_aget(InputToGameKeyMapping__uget_mappedGameKeys(this), l_index)))
            if (jexc != 0) {
    break
    }
            if jt(jb(l_nextKey < l_smallestKey)) {
                l_smallestKey = l_nextKey
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return l_smallestKey
    return 0
    return 0
}
func InputToGameKeyMapping__m_init_1__pO(this int64, p_canvas int64) int64 {
    var l_canvas int64 = p_canvas
    _ = l_canvas
        for {
            var l_negativePlatformToGameKeyMapping int64 = jr_newArray(0)
            _ = l_negativePlatformToGameKeyMapping
            if (jexc != 0) {
    break
    }
            var l_smallestKey int64 = jm_getSmallestCanvasGameKeyCode_1__hO__xCanvas(this, l_canvas)
            _ = l_smallestKey
            if (jexc != 0) {
    break
    }
            if jt(jb(l_smallestKey < 0)) {
                l_smallestKey = ji(l_smallestKey - 1)
                if jt(jb(l_smallestKey < (-256))) {
                    l_smallestKey = (-256)
                }
                l_negativePlatformToGameKeyMapping = jr_newArray(ji(0 - l_smallestKey))
                if (jexc != 0) {
    break
    }
                {
                    var l_index int64 = jr_alen(l_negativePlatformToGameKeyMapping)
                _ = l_index
                    var jfirst_N78612 bool = true
_ = jfirst_N78612
                    for {
                        jfirst_N78612 = false
                        if (!jt(jb(jr_predec(&l_index) >= 0))) {
                            break
                        }
                    jr_aset(l_negativePlatformToGameKeyMapping, l_index, jgetf_NONE(InputToGameKeyMapping__uget_gameKeyFactory(this)))
                    if (jexc != 0) {
    break
    }
                    }
                }
                if (jexc != 0) {
    break
    }
                InputToGameKeyMapping__uset_negativePlatformToGameKeyMapping(this, l_negativePlatformToGameKeyMapping)
            }
            {
                var l_index int64 = jr_alen(InputToGameKeyMapping__uget_mappedGameKeys(this))
            _ = l_index
                var jfirst_N78762 bool = true
_ = jfirst_N78762
                for {
                    jfirst_N78762 = false
                    if (!jt(jb(jr_predec(&l_index) >= 0))) {
                        break
                    }
                jm_initGameKey_2__hOO(this, l_canvas, jr_aget(InputToGameKeyMapping__uget_mappedGameKeys(this), l_index))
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
        if (jexc != 0 && (jr_catch(jcid_Throwable))) {
            var l_t int64 = jexc
_ = l_t
            jexc = 0
            jm_put_4__hSOSU(InputToGameKeyMapping__uget_logUtil(this), jgetf_EXCEPTION(InputToGameKeyMapping__uget_commonStrings(this)), this, jgetf_INIT(InputToGameKeyMapping__uget_commonStrings(this)), l_t)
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
func InputToGameKeyMapping__m_getInstanceForCanvas_2__pOI(this int64, p_canvas int64, p_id int64) int64 {
    var l_canvas int64 = p_canvas
    _ = l_canvas
    var l_id int64 = p_id
    _ = l_id
        if jt(jb(jt(jb(l_id >= 0)) && jt(jb(l_id < jr_alen(InputToGameKeyMapping__uget_platformToGameKeyMapping(this)))))) {
            return jr_aget(InputToGameKeyMapping__uget_platformToGameKeyMapping(this), l_id)
        } else if jt(jb(jt(jb(l_id < 0)) && jt(jb(ji(0 - l_id) < jr_alen(InputToGameKeyMapping__uget_negativePlatformToGameKeyMapping(this)))))) {
            return jr_aget(InputToGameKeyMapping__uget_negativePlatformToGameKeyMapping(this), ji(0 - l_id))
        } else {
            return jgetf_NONE(InputToGameKeyMapping__uget_gameKeyFactory(this))
        }
    return 0
    return 0
}
func InputToGameKeyMapping__m_getInstance_1__pI(this int64, p_id int64) int64 {
    var l_id int64 = p_id
    _ = l_id
        if jt(jb(jt(jb(l_id >= 0)) && jt(jb(l_id < jr_alen(InputToGameKeyMapping__uget_platformToGameKeyMapping(this)))))) {
            return jr_aget(InputToGameKeyMapping__uget_platformToGameKeyMapping(this), l_id)
        } else if jt(jb(jt(jb(l_id < 0)) && jt(jb(ji(0 - l_id) < jr_alen(InputToGameKeyMapping__uget_negativePlatformToGameKeyMapping(this)))))) {
            return jr_aget(InputToGameKeyMapping__uget_negativePlatformToGameKeyMapping(this), ji(0 - l_id))
        } else {
            return jgetf_NONE(InputToGameKeyMapping__uget_gameKeyFactory(this))
        }
    return 0
    return 0
}
var jls_5c988ffb167b int64 = 0
var jls_fda513bb8cdb int64 = 0


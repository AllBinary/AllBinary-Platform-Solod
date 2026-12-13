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
// jpackage org.allbinary.game.input

// jclass InputFactory extends Object
// jfield InputFactory logUtil commonStrings KEY_CODE_LABEL DEVICE_ID_LABEL MAX inputIntegerArray NO_INPUT
var InputFactory__sinit int64 = 0
var InputFactory__sv_instance int64 = 0
func InputFactory__sget_instance() int64 {
    InputFactory__clinit()
    return InputFactory__sv_instance
    return 0
}
func InputFactory__sset_instance(v int64) int64 {
    InputFactory__clinit()
    InputFactory__sv_instance = v
    return v
    return 0
}
func InputFactory__clinit() int64 {
    if (InputFactory__sinit != 0) {
        return 0
    }
    InputFactory__sinit = 1
    Object__clinit()
    InputFactory__sv_instance = jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    return 0
    return 0
}
func InputFactory__initFields(this int64) int64 {
    InputFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    InputFactory__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    InputFactory__uset_KEY_CODE_LABEL(this, jr_literal(&jls_6b4a1bb83626, "KeyCode: "))
    if (jexc != 0) {
        return 0
    }
    InputFactory__uset_DEVICE_ID_LABEL(this, jr_literal(&jls_725d42557408, "DeviceId: "))
    if (jexc != 0) {
        return 0
    }
    InputFactory__uset_MAX(this, jm_getMin_0(SmallIntegerSingletonFactory__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    InputFactory__uset_inputIntegerArray(this, jr_newArray(InputFactory__uget_MAX(this)))
    if (jexc != 0) {
        return 0
    }
    InputFactory__uset_NO_INPUT(this, Input__new_2(0, jgetf_UNKNOWN(InputFactory__uget_commonStrings(this))))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func InputFactory__s_getInstance_0() int64 {
    InputFactory__clinit()
        if jt(jb(InputFactory__sget_instance() == jgetf_NULL_OBJECT(NullUtil__s_getInstance_0()))) {
            InputFactory__sset_instance(InputFactory__new_0())
            if (jexc != 0) {
    return 0
    }
        }
        return InputFactory__sget_instance()
    return 0
    return 0
}
func InputFactory__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    InputFactory__initFields(this)
        var l_size int64 = jr_alen(InputFactory__uget_inputIntegerArray(this))
        _ = l_size
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N68488 bool = true
_ = jfirst_N68488
            for {
                if (!jfirst_N68488) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N68488 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            jr_aset(InputFactory__uget_inputIntegerArray(this), l_index, InputFactory__uget_NO_INPUT(this))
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
func InputFactory__new_0() int64 {
    InputFactory__clinit()
    var this int64 = jnew(jcid_InputFactory, jsize_InputFactory)
    _ = this
    InputFactory__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func InputFactory__m_add_2__pIO(this int64, p_id int64, p_input int64) int64 {
    var l_id int64 = p_id
    _ = l_id
    var l_input int64 = p_input
    _ = l_input
        jr_aset(InputFactory__uget_inputIntegerArray(this), l_id, l_input)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func InputFactory__m_getInstanceById_1__pI(this int64, p_id int64) int64 {
    var l_id int64 = p_id
    _ = l_id
        if jt(jb(l_id < 0)) {
            l_id = ji(0 - l_id)
        }
        if jt(jb(l_id > jr_alen(InputFactory__uget_inputIntegerArray(this)))) {
            jm_putF_3__hSOS(InputFactory__uget_logUtil(this), jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jr_literal(&jls_3c3572bdca1c, "Warning id: ")), l_id)), this, jgetf_GET_INSTANCE(InputFactory__uget_commonStrings(this)))
            if (jexc != 0) {
    return 0
    }
            return InputFactory__uget_NO_INPUT(this)
        }
        return jr_aget(InputFactory__uget_inputIntegerArray(this), l_id)
    return 0
    return 0
}
var jls_6b4a1bb83626 int64 = 0
var jls_725d42557408 int64 = 0
var jls_3c3572bdca1c int64 = 0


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
// jpackage org.allbinary.layer

// jclass LayerManagerLogging extends LayerManagerLoggingBase
// jfield LayerManagerLogging logUtil stringBuilder APPEND APPEND_ _AT_ ATTEMPT_REMOVE_ REMOVE_ REMOVE DID_NOT_REMOVE CLEAR
var LayerManagerLogging__sinit int64 = 0
var LayerManagerLogging__sv_instance int64 = 0
func LayerManagerLogging__sget_instance() int64 {
    LayerManagerLogging__clinit()
    return LayerManagerLogging__sv_instance
    return 0
}
func LayerManagerLogging__sset_instance(v int64) int64 {
    LayerManagerLogging__clinit()
    LayerManagerLogging__sv_instance = v
    return v
    return 0
}
var LayerManagerLogging__sv_removeFailed int64 = 0
func LayerManagerLogging__sget_removeFailed() int64 {
    LayerManagerLogging__clinit()
    return LayerManagerLogging__sv_removeFailed
    return 0
}
func LayerManagerLogging__sset_removeFailed(v int64) int64 {
    LayerManagerLogging__clinit()
    LayerManagerLogging__sv_removeFailed = v
    return v
    return 0
}
func LayerManagerLogging__clinit() int64 {
    if (LayerManagerLogging__sinit != 0) {
        return 0
    }
    LayerManagerLogging__sinit = 1
    LayerManagerLoggingBase__clinit()
    LayerManagerLogging__sv_instance = LayerManagerLogging__new_0()
    LayerManagerLogging__sv_removeFailed = 0
    return 0
    return 0
}
func LayerManagerLogging__initFields(this int64) int64 {
    LayerManagerLogging__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    LayerManagerLogging__uset_stringBuilder(this, StringMaker__new_0())
    if (jexc != 0) {
        return 0
    }
    LayerManagerLogging__uset_APPEND(this, jr_literal(&jls_df2c019f0cf8, "append"))
    if (jexc != 0) {
        return 0
    }
    LayerManagerLogging__uset_APPEND_(this, jr_literal(&jls_8459ea125af5, " append: "))
    if (jexc != 0) {
        return 0
    }
    LayerManagerLogging__uset__AT_(this, jr_literal(&jls_9ebda68ba89a, " at: "))
    if (jexc != 0) {
        return 0
    }
    LayerManagerLogging__uset_ATTEMPT_REMOVE_(this, jr_literal(&jls_b875b8710615, " Remove Attempt: "))
    if (jexc != 0) {
        return 0
    }
    LayerManagerLogging__uset_REMOVE_(this, jr_literal(&jls_0f6cd95d2176, " Remove: "))
    if (jexc != 0) {
        return 0
    }
    LayerManagerLogging__uset_REMOVE(this, jr_literal(&jls_9a2dd32a509a, "remove"))
    if (jexc != 0) {
        return 0
    }
    LayerManagerLogging__uset_DID_NOT_REMOVE(this, jr_literal(&jls_5c062e089215, " Did not remove: "))
    if (jexc != 0) {
        return 0
    }
    LayerManagerLogging__uset_CLEAR(this, jr_literal(&jls_29d05ce3d6fe, " Clear List"))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func LayerManagerLogging__init_0(this int64) int64 {
    LayerManagerLoggingBase__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return LayerManagerLogging__initFields(this)
    return 0
}
func LayerManagerLogging__new_0() int64 {
    LayerManagerLogging__clinit()
    var this int64 = jnew(jcid_LayerManagerLogging, jsize_LayerManagerLogging)
    _ = this
    LayerManagerLogging__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func LayerManagerLogging__s_getInstance_0() int64 {
    LayerManagerLogging__clinit()
        return LayerManagerLogging__sget_instance()
    return 0
    return 0
}
func LayerManagerLogging__m_append_1__pO(this int64, p_layerInterface int64) int64 {
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
        jm_delete_2__hII(LayerManagerLogging__uget_stringBuilder(this), 0, jm_length_0(LayerManagerLogging__uget_stringBuilder(this)))
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(LayerManagerLogging__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_appendint_1__hI(LayerManagerLogging__uget_stringBuilder(this), jm_hashCode_1__hO(TsUtil__s_getInstance_0(), this)), LayerManagerLogging__uget_APPEND_(this)), jm_getName_0(l_layerInterface))), this, LayerManagerLogging__uget_APPEND(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func LayerManagerLogging__m_appendAt_2__pOI(this int64, p_layerInterface int64, p_index int64) int64 {
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
    var l_index int64 = p_index
    _ = l_index
        jm_delete_2__hII(LayerManagerLogging__uget_stringBuilder(this), 0, jm_length_0(LayerManagerLogging__uget_stringBuilder(this)))
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(LayerManagerLogging__uget_logUtil(this), jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(jm_append_1__hS(jm_append_1__hS(jm_appendint_1__hI(LayerManagerLogging__uget_stringBuilder(this), jm_hashCode_1__hO(TsUtil__s_getInstance_0(), this)), LayerManagerLogging__uget_APPEND_(this)), jm_getName_0(l_layerInterface)), LayerManagerLogging__uget__AT_(this)), l_index)), this, LayerManagerLogging__uget_APPEND(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func LayerManagerLogging__m_remove_1__pO(this int64, p_layerInterface int64) int64 {
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
        if jt(jb(l_layerInterface == 0)) {
            jm_delete_2__hII(LayerManagerLogging__uget_stringBuilder(this), 0, jm_length_0(LayerManagerLogging__uget_stringBuilder(this)))
            if (jexc != 0) {
    return 0
    }
            jm_putF_3__hSOS(LayerManagerLogging__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_appendint_1__hI(LayerManagerLogging__uget_stringBuilder(this), jm_hashCode_1__hO(TsUtil__s_getInstance_0(), this)), LayerManagerLogging__uget_ATTEMPT_REMOVE_(this)), jm_toString_1__hO__xAllBinaryLayer(StringUtil__s_getInstance_0(), l_layerInterface))), this, LayerManagerLogging__uget_REMOVE(this))
            if (jexc != 0) {
    return 0
    }
        } else {
            jm_delete_2__hII(LayerManagerLogging__uget_stringBuilder(this), 0, jm_length_0(LayerManagerLogging__uget_stringBuilder(this)))
            if (jexc != 0) {
    return 0
    }
            jm_putF_3__hSOS(LayerManagerLogging__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_appendint_1__hI(LayerManagerLogging__uget_stringBuilder(this), jm_hashCode_1__hO(TsUtil__s_getInstance_0(), this)), LayerManagerLogging__uget_ATTEMPT_REMOVE_(this)), jm_getName_0(l_layerInterface))), this, LayerManagerLogging__uget_REMOVE(this))
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func LayerManagerLogging__m_removeResult_3__pOOZ(this int64, p_layerManager int64, p_layerInterface int64, p_result int64) int64 {
    var l_layerManager int64 = p_layerManager
    _ = l_layerManager
    var l_layerInterface int64 = p_layerInterface
    _ = l_layerInterface
    var l_result int64 = p_result
    _ = l_result
        if jt(jb(l_layerInterface == 0)) {
            jm_delete_2__hII(LayerManagerLogging__uget_stringBuilder(this), 0, jm_length_0(LayerManagerLogging__uget_stringBuilder(this)))
            if (jexc != 0) {
    return 0
    }
            jm_putF_3__hSOS(LayerManagerLogging__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_appendint_1__hI(LayerManagerLogging__uget_stringBuilder(this), jm_hashCode_1__hO(TsUtil__s_getInstance_0(), this)), LayerManagerLogging__uget_REMOVE_(this)), jm_toString_1__hO__xAllBinaryLayer(StringUtil__s_getInstance_0(), l_layerInterface))), this, LayerManagerLogging__uget_REMOVE(this))
            if (jexc != 0) {
    return 0
    }
        } else if jt(l_result) {
            if jt(LayerManagerLogging__sget_removeFailed()) {
                jm_delete_2__hII(LayerManagerLogging__uget_stringBuilder(this), 0, jm_length_0(LayerManagerLogging__uget_stringBuilder(this)))
                if (jexc != 0) {
    return 0
    }
                jm_putF_3__hSOS(LayerManagerLogging__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_appendint_1__hI(LayerManagerLogging__uget_stringBuilder(this), jm_hashCode_1__hO(TsUtil__s_getInstance_0(), this)), LayerManagerLogging__uget_REMOVE_(this)), jm_getName_0(l_layerInterface))), this, LayerManagerLogging__uget_REMOVE(this))
                if (jexc != 0) {
    return 0
    }
            }
        } else {
            jm_delete_2__hII(LayerManagerLogging__uget_stringBuilder(this), 0, jm_length_0(LayerManagerLogging__uget_stringBuilder(this)))
            if (jexc != 0) {
    return 0
    }
            jm_putF_3__hSOS(LayerManagerLogging__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_append_1__hS(jm_appendint_1__hI(LayerManagerLogging__uget_stringBuilder(this), jm_hashCode_1__hO(TsUtil__s_getInstance_0(), this)), LayerManagerLogging__uget_DID_NOT_REMOVE(this)), jm_getName_0(l_layerInterface))), this, LayerManagerLogging__uget_REMOVE(this))
            if (jexc != 0) {
    return 0
    }
            LayerManagerLogging__sset_removeFailed(1)
        }
    return 0
    return 0
}
func LayerManagerLogging__m_log_1__pO(this int64, p_layerManager int64) int64 {
    var l_layerManager int64 = p_layerManager
    _ = l_layerManager
        jm_delete_2__hII(LayerManagerLogging__uget_stringBuilder(this), 0, jm_length_0(LayerManagerLogging__uget_stringBuilder(this)))
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jm_getSize_0(l_layerManager)
        _ = l_size
        if (jexc != 0) {
    return 0
    }
        var l_commonSeps int64 = CommonSeps__s_getInstance_0()
        _ = l_commonSeps
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(jm_append_1__hS(LayerManagerLogging__uget_stringBuilder(this), Integer__s_toHexString_1__hI(jm_hashCode_1__hO__xLayerManager(TsUtil__s_getInstance_0(), l_layerManager))), jgetf_COLON_SEP(l_commonSeps))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(jm_appendint_1__hI(LayerManagerLogging__uget_stringBuilder(this), l_size), jgetf_COLON_SEP(l_commonSeps))
        if (jexc != 0) {
    return 0
    }
        var l_allBinaryLayer int64 = 0
        _ = l_allBinaryLayer
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N72931 bool = true
_ = jfirst_N72931
            for {
                if (!jfirst_N72931) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N72931 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            l_allBinaryLayer = (jm_getLayerAt_1__hI(l_layerManager, l_index))
            if (jexc != 0) {
    break
    }
            jm_append_1__hS(jm_append_1__hS(LayerManagerLogging__uget_stringBuilder(this), jm_getName_0(l_allBinaryLayer)), jgetf_COMMA(l_commonSeps))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(LayerManagerLogging__uget_logUtil(this), jm_toString_0(LayerManagerLogging__uget_stringBuilder(this)), this, LayerManagerLogging__uget_REMOVE(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func LayerManagerLogging__m_clear_0(this int64) int64 {
        jm_delete_2__hII(LayerManagerLogging__uget_stringBuilder(this), 0, jm_length_0(LayerManagerLogging__uget_stringBuilder(this)))
        if (jexc != 0) {
    return 0
    }
        jm_putF_3__hSOS(LayerManagerLogging__uget_logUtil(this), jm_toString_0(jm_append_1__hS(jm_appendint_1__hI(LayerManagerLogging__uget_stringBuilder(this), jm_hashCode_1__hO(TsUtil__s_getInstance_0(), this)), LayerManagerLogging__uget_CLEAR(this))), this, LayerManagerLogging__uget_CLEAR(this))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
var jls_df2c019f0cf8 int64 = 0
var jls_8459ea125af5 int64 = 0
var jls_9ebda68ba89a int64 = 0
var jls_b875b8710615 int64 = 0
var jls_0f6cd95d2176 int64 = 0
var jls_9a2dd32a509a int64 = 0
var jls_5c062e089215 int64 = 0
var jls_29d05ce3d6fe int64 = 0


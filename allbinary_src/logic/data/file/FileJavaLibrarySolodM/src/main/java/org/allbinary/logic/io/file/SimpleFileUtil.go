// 
// AllBinary Open License Version 1 
// Copyright (c) 2025 AllBinary 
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
// jpackage org.allbinary.logic.io.file

// jclass SimpleFileUtil extends Object
// jfield SimpleFileUtil logUtil NULL_WRITER NULL_READER commonStrings nullUtil streamUtil
var SimpleFileUtil__sinit int64 = 0
var SimpleFileUtil__sv_instance int64 = 0
func SimpleFileUtil__sget_instance() int64 {
    SimpleFileUtil__clinit()
    return SimpleFileUtil__sv_instance
    return 0
}
func SimpleFileUtil__sset_instance(v int64) int64 {
    SimpleFileUtil__clinit()
    SimpleFileUtil__sv_instance = v
    return v
    return 0
}
func SimpleFileUtil__clinit() int64 {
    if (SimpleFileUtil__sinit != 0) {
        return 0
    }
    SimpleFileUtil__sinit = 1
    Object__clinit()
    SimpleFileUtil__sv_instance = SimpleFileUtil__new_0()
    return 0
    return 0
}
func SimpleFileUtil__initFields(this int64) int64 {
    SimpleFileUtil__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    SimpleFileUtil__uset_NULL_WRITER(this, SimpleFileUtil__s_nullWriter_0())
    if (jexc != 0) {
        return 0
    }
    SimpleFileUtil__uset_NULL_READER(this, SimpleFileUtil__s_nullReader_0())
    if (jexc != 0) {
        return 0
    }
    SimpleFileUtil__uset_commonStrings(this, CommonStrings__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    SimpleFileUtil__uset_nullUtil(this, NullUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    SimpleFileUtil__uset_streamUtil(this, StreamUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func SimpleFileUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return SimpleFileUtil__initFields(this)
    return 0
}
func SimpleFileUtil__new_0() int64 {
    SimpleFileUtil__clinit()
    var this int64 = jnew(jcid_SimpleFileUtil, jsize_SimpleFileUtil)
    _ = this
    SimpleFileUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SimpleFileUtil__s_getInstance_0() int64 {
    SimpleFileUtil__clinit()
        return SimpleFileUtil__sget_instance()
    return 0
    return 0
}
func SimpleFileUtil__s_nullOutputStream_0() int64 {
    SimpleFileUtil__clinit()
        return NullOutputStream__sget_NULL_OUTPUT_STREAM()
    return 0
    return 0
}
func SimpleFileUtil__s_nullWriter_0() int64 {
    SimpleFileUtil__clinit()
        return NullWriter__sget_NULL_WRITER()
    return 0
    return 0
}
func SimpleFileUtil__s_nullReader_0() int64 {
    SimpleFileUtil__clinit()
        return NullReader__sget_NULL_READER()
    return 0
    return 0
}
func SimpleFileUtil__m_loadFileAsList_3__pOIA(this int64, p_inputStream int64, p_max int64, p_byteArray1 int64) int64 {
    var l_inputStream int64 = p_inputStream
    _ = l_inputStream
    var l_max int64 = p_max
    _ = l_max
    var l_byteArray1 int64 = p_byteArray1
    _ = l_byteArray1
        return jm_loadFileAsListReturnLine_4__hOIAI(this, l_inputStream, l_max, l_byteArray1, 0)
    return 0
    return 0
}
func SimpleFileUtil__m_loadFileAsListReturnLine_4__pOIAI(this int64, p_inputStream int64, p_max int64, p_byteArray1 int64, p_includeReturnLine int64) int64 {
    var l_inputStream int64 = p_inputStream
    _ = l_inputStream
    var l_max int64 = p_max
    _ = l_max
    var l_byteArray1 int64 = p_byteArray1
    _ = l_byteArray1
    var l_includeReturnLine int64 = p_includeReturnLine
    _ = l_includeReturnLine
        var l_stringList int64 = BasicArrayListD__new_0()
        _ = l_stringList
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_inputStream == 0)) {
            return l_stringList
        }
        var l_byteArray int64 = jgetf_NULL_BYTE_ARRAY(SimpleFileUtil__uget_nullUtil(this))
        _ = l_byteArray
        for {
            var l_outputStream2 int64 = ByteArrayOutputStream__new_1(l_max)
            _ = l_outputStream2
            if (jexc != 0) {
    break
    }
            l_byteArray = jm_getByteArray_3__hOOA(SimpleFileUtil__uget_streamUtil(this), l_inputStream, l_outputStream2, l_byteArray1)
            if (jexc != 0) {
    break
    }
            jm_close_1__hO__xInputStream(SimpleFileUtil__uget_streamUtil(this), l_inputStream)
            if (jexc != 0) {
    break
    }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_close_1__hO__xInputStream(SimpleFileUtil__uget_streamUtil(this), l_inputStream)
            if (jexc != 0) {
    return 0
    }
            jm_put_4__hSOSU(SimpleFileUtil__uget_logUtil(this), jgetf_EXCEPTION(SimpleFileUtil__uget_commonStrings(this)), this, jgetf_ADD(SimpleFileUtil__uget_commonStrings(this)), l_e)
            if (jexc != 0) {
    return 0
    }
        }
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_byteArray == 0)) {
            return l_stringList
        }
        var l_size int64 = jr_alen(l_byteArray)
        _ = l_size
        var l_index int64 = 0
        _ = l_index
        var l_startIndex int64 = 0
        _ = l_startIndex
        var l_returnLine int64 = 0
        _ = l_returnLine
        for jt(jb(l_index < l_size)) {
            l_startIndex = l_index
            for jt(jb(jt(jb(l_index < ji(l_size - 1))) && jt(jb(jr_aget(l_byteArray, l_index) != jr_i8(10))))) {
                l_index = ji(l_index + 1)
            }
            if (jexc != 0) {
    break
    }
            if jt(jb(l_includeReturnLine == 0)) {
                if jt(jb(jt(jb(l_index > 0)) && jt(jb(jr_aget(l_byteArray, ji(l_index - 1)) == jr_i8(13))))) {
                    l_returnLine = 1
                } else {
                    l_returnLine = 0
                }
            }
            var l_s int64 = jr_newString3(l_byteArray, l_startIndex, (ji(ji(ji(l_index + l_includeReturnLine) - l_returnLine) - l_startIndex)))
            _ = l_s
            if (jexc != 0) {
    break
    }
            jm_add_1__hS(l_stringList, l_s)
            if (jexc != 0) {
    break
    }
            l_index = ji(l_index + 1)
        }
        if (jexc != 0) {
    return 0
    }
        return l_stringList
    return 0
    return 0
}
func SimpleFileUtil__m_createStringFromArrayOfStrings_1__pA(this int64, p_stringArray int64) int64 {
    var l_stringArray int64 = p_stringArray
    _ = l_stringArray
        var l_stringMaker int64 = StringMaker__new_0()
        _ = l_stringMaker
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jr_alen(l_stringArray)
        _ = l_size
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N73413 bool = true
_ = jfirst_N73413
            for {
                if (!jfirst_N73413) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N73413 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            jm_append_1__hS(l_stringMaker, jr_aget(l_stringArray, l_index))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringMaker)
    return 0
    return 0
}


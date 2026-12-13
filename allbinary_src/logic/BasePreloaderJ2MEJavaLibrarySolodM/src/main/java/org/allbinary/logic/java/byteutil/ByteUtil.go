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
// jpackage org.allbinary.logic.java.byteutil

// jclass ByteUtil extends Object
var ByteUtil__sinit int64 = 0
var ByteUtil__sv_instance int64 = 0
func ByteUtil__sget_instance() int64 {
    ByteUtil__clinit()
    return ByteUtil__sv_instance
    return 0
}
func ByteUtil__sset_instance(v int64) int64 {
    ByteUtil__clinit()
    ByteUtil__sv_instance = v
    return v
    return 0
}
func ByteUtil__clinit() int64 {
    if (ByteUtil__sinit != 0) {
        return 0
    }
    ByteUtil__sinit = 1
    Object__clinit()
    ByteUtil__sv_instance = ByteUtil__new_0()
    return 0
    return 0
}
func ByteUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func ByteUtil__s_getInstance_0() int64 {
    ByteUtil__clinit()
        return ByteUtil__sget_instance()
    return 0
    return 0
}
func ByteUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    ByteUtil__initFields(this)
    return 0
    return 0
}
func ByteUtil__new_0() int64 {
    ByteUtil__clinit()
    var this int64 = jnew(jcid_ByteUtil, jsize_ByteUtil)
    _ = this
    ByteUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func ByteUtil__m_xor_2__pAI(this int64, p_array int64, p_mask int64) int64 {
    var l_array int64 = p_array
    _ = l_array
    var l_mask int64 = p_mask
    _ = l_mask
        var l_bytes int64 = jr_newArray(jr_alen(l_array))
        _ = l_bytes
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jr_alen(l_array)
        _ = l_size
        var l_index int64 = 0
        _ = l_index
        var l_currentByte int64 = 0
        _ = l_currentByte
        for jt(jb(l_index < l_size)) {
            l_currentByte = jr_aget(l_array, l_index)
            if (jexc != 0) {
    break
    }
            jr_aset(l_bytes, l_index, jr_i8(((l_currentByte ^ l_mask))))
            if (jexc != 0) {
    break
    }
            l_index = ji(l_index + 1)
        }
        if (jexc != 0) {
    return 0
    }
        return l_bytes
    return 0
    return 0
}
func ByteUtil__m_not_1__pA(this int64, p_array int64) int64 {
    var l_array int64 = p_array
    _ = l_array
        var l_bytes int64 = jr_newArray(jr_alen(l_array))
        _ = l_bytes
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = jr_alen(l_array)
        _ = l_size
        var l_index int64 = 0
        _ = l_index
        for jt(jb(l_index < l_size)) {
            jr_aset(l_bytes, l_index, jr_i8((^jr_aget(l_array, l_index))))
            if (jexc != 0) {
    break
    }
            l_index = ji(l_index + 1)
        }
        if (jexc != 0) {
    return 0
    }
        return l_bytes
    return 0
    return 0
}
func ByteUtil__m_xorByte_2__pAI(this int64, p_array int64, p_index int64) int64 {
    var l_array int64 = p_array
    _ = l_array
    var l_index int64 = p_index
    _ = l_index
        var l_mask int64 = 0
        _ = l_mask
        if jt(jb(l_index == 0)) {
            l_mask = 1
        }
        if jt(jb(l_index == 1)) {
            l_mask = 2
        }
        if jt(jb(l_index == 2)) {
            l_mask = 4
        }
        if jt(jb(l_index == 3)) {
            l_mask = 8
        }
        if jt(jb(l_index == 4)) {
            l_mask = 16
        }
        if jt(jb(l_index == 5)) {
            l_mask = 32
        }
        if jt(jb(l_index == 6)) {
            l_mask = 64
        }
        if jt(jb(l_index == 7)) {
            l_mask = jr_i8((-127))
        }
        return jm_xor_2__hAI(this, l_array, l_mask)
    return 0
    return 0
}
func ByteUtil__m_compare_2__pAA(this int64, p_newByteArray int64, p_oldByteArray int64) int64 {
    var l_newByteArray int64 = p_newByteArray
    _ = l_newByteArray
    var l_oldByteArray int64 = p_oldByteArray
    _ = l_oldByteArray
        if jt(jb(jr_alen(l_newByteArray) != jr_alen(l_oldByteArray))) {
            return 0
        } else {
        }
        var l_size int64 = jr_alen(l_newByteArray)
        _ = l_size
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N67088 bool = true
_ = jfirst_N67088
            for {
                if (!jfirst_N67088) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N67088 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            if jt(jb(jr_aget(l_newByteArray, l_index) != jr_aget(l_oldByteArray, l_index))) {
                return 0
            }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return 1
    return 0
    return 0
}
func ByteUtil__m_compareWithStats_4__pAIAA(this int64, p_newByteArray int64, p_newSize int64, p_oldByteArray int64, p_stats int64) int64 {
    var l_newByteArray int64 = p_newByteArray
    _ = l_newByteArray
    var l_newSize int64 = p_newSize
    _ = l_newSize
    var l_oldByteArray int64 = p_oldByteArray
    _ = l_oldByteArray
    var l_stats int64 = p_stats
    _ = l_stats
        if jt(jb(l_newSize != jr_alen(l_oldByteArray))) {
            jr_aset(l_stats, 0, (-1))
            if (jexc != 0) {
    return 0
    }
            jr_aset(l_stats, 2, l_newSize)
            if (jexc != 0) {
    return 0
    }
            jr_aset(l_stats, 3, jr_alen(l_oldByteArray))
            if (jexc != 0) {
    return 0
    }
            return 0
        } else {
            jr_aset(l_stats, 0, l_newSize)
            if (jexc != 0) {
    return 0
    }
        }
        jr_aset(l_stats, 1, 0)
        if (jexc != 0) {
    return 0
    }
        var l_size int64 = l_newSize
        _ = l_size
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N67576 bool = true
_ = jfirst_N67576
            for {
                if (!jfirst_N67576) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N67576 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            if jt(jb(jr_aget(l_newByteArray, l_index) != jr_aget(l_oldByteArray, l_index))) {
                return 0
            }
            jr_aset(l_stats, 1, ji(jr_aget(l_stats, 1) + 1))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return 1
    return 0
    return 0
}


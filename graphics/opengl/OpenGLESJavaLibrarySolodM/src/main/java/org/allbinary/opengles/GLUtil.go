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
// jpackage org.allbinary.opengles

// jclass GLUtil extends Object
// jfield GLUtil BYTES_PER_FLOAT NULL_FLOAT_BUFFER
var GLUtil__sinit int64 = 0
var GLUtil__sv_instance int64 = 0
func GLUtil__sget_instance() int64 {
    GLUtil__clinit()
    return GLUtil__sv_instance
    return 0
}
func GLUtil__sset_instance(v int64) int64 {
    GLUtil__clinit()
    GLUtil__sv_instance = v
    return v
    return 0
}
func GLUtil__clinit() int64 {
    if (GLUtil__sinit != 0) {
        return 0
    }
    GLUtil__sinit = 1
    Object__clinit()
    GLUtil__sv_instance = GLUtil__new_0()
    return 0
    return 0
}
func GLUtil__initFields(this int64) int64 {
    GLUtil__uset_BYTES_PER_FLOAT(this, 4)
    if (jexc != 0) {
        return 0
    }
    GLUtil__uset_NULL_FLOAT_BUFFER(this, jm_asFloatBuffer_0(ByteBuffer__s_allocateDirect_1__hI(0)))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func GLUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return GLUtil__initFields(this)
    return 0
}
func GLUtil__new_0() int64 {
    GLUtil__clinit()
    var this int64 = jnew(jcid_GLUtil, jsize_GLUtil)
    _ = this
    GLUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func GLUtil__s_getInstance_0() int64 {
    GLUtil__clinit()
        return GLUtil__sget_instance()
    return 0
    return 0
}
func GLUtil__m_makeFloatBuffer3_3__pDDD(this int64, p_p_a int64, p_p_b int64, p_p_c int64) int64 {
    var l_p_a int64 = p_p_a
    _ = l_p_a
    var l_p_b int64 = p_p_b
    _ = l_p_b
    var l_p_c int64 = p_p_c
    _ = l_p_c
        var l_b int64 = ByteBuffer__s_allocateDirect_1__hI(ji(3 * GLUtil__uget_BYTES_PER_FLOAT(this)))
        _ = l_b
        if (jexc != 0) {
    return 0
    }
        jm_order_1__hU(l_b, ByteOrder__s_nativeOrder_0())
        if (jexc != 0) {
    return 0
    }
        var l_buffer int64 = jm_asFloatBuffer_0(l_b)
        _ = l_buffer
        if (jexc != 0) {
    return 0
    }
        jm_put_1__hD(l_buffer, l_p_a)
        if (jexc != 0) {
    return 0
    }
        jm_put_1__hD(l_buffer, l_p_b)
        if (jexc != 0) {
    return 0
    }
        jm_put_1__hD(l_buffer, l_p_c)
        if (jexc != 0) {
    return 0
    }
        jm_position_2__hOI__xFloatBuffer_int(this, l_buffer, 0)
        if (jexc != 0) {
    return 0
    }
        return l_buffer
    return 0
    return 0
}
func GLUtil__m_makeFloatBuffer4_4__pDDDD(this int64, p_p_a int64, p_p_b int64, p_p_c int64, p_p_d int64) int64 {
    var l_p_a int64 = p_p_a
    _ = l_p_a
    var l_p_b int64 = p_p_b
    _ = l_p_b
    var l_p_c int64 = p_p_c
    _ = l_p_c
    var l_p_d int64 = p_p_d
    _ = l_p_d
        var l_b int64 = ByteBuffer__s_allocateDirect_1__hI(ji(4 * GLUtil__uget_BYTES_PER_FLOAT(this)))
        _ = l_b
        if (jexc != 0) {
    return 0
    }
        jm_order_1__hU(l_b, ByteOrder__s_nativeOrder_0())
        if (jexc != 0) {
    return 0
    }
        var l_buffer int64 = jm_asFloatBuffer_0(l_b)
        _ = l_buffer
        if (jexc != 0) {
    return 0
    }
        jm_put_1__hD(l_buffer, l_p_a)
        if (jexc != 0) {
    return 0
    }
        jm_put_1__hD(l_buffer, l_p_b)
        if (jexc != 0) {
    return 0
    }
        jm_put_1__hD(l_buffer, l_p_c)
        if (jexc != 0) {
    return 0
    }
        jm_put_1__hD(l_buffer, l_p_d)
        if (jexc != 0) {
    return 0
    }
        jm_position_2__hOI__xFloatBuffer_int(this, l_buffer, 0)
        if (jexc != 0) {
    return 0
    }
        return l_buffer
    return 0
    return 0
}
func GLUtil__m_makeFloatBuffer_1__pO(this int64, p_byteBuffer int64) int64 {
    var l_byteBuffer int64 = p_byteBuffer
    _ = l_byteBuffer
        var l_b int64 = ByteBuffer__s_allocateDirect_1__hU(ji(jm_limit_0(l_byteBuffer) * GLUtil__uget_BYTES_PER_FLOAT(this)))
        _ = l_b
        if (jexc != 0) {
    return 0
    }
        jm_order_1__hU(l_b, ByteOrder__s_nativeOrder_0())
        if (jexc != 0) {
    return 0
    }
        var l_buffer int64 = jm_asFloatBuffer_0(l_b)
        _ = l_buffer
        if (jexc != 0) {
    return 0
    }
        var l_unsigned int64 = 0
        _ = l_unsigned
        var l_v int64 = 0
        _ = l_v
        for jt(jm_hasRemaining_0(l_byteBuffer)) {
            l_unsigned = ((ji(jm_get_0(l_byteBuffer))) & 255)
            if (jexc != 0) {
    break
    }
            l_v = jd2f(jd(jf((jd2f(jl2d(l_unsigned)))) / jf(jd(255.0))))
            jm_put_1__hD(l_buffer, l_v)
            if (jexc != 0) {
    break
    }
        }
        if (jexc != 0) {
    return 0
    }
        jm_position_2__hOI__xFloatBuffer_int(this, l_buffer, 0)
        if (jexc != 0) {
    return 0
    }
        return l_buffer
    return 0
    return 0
}
func GLUtil__m_position_2__pOI(this int64, p_buffer int64, p_newPosition int64) int64 {
    var l_buffer int64 = p_buffer
    _ = l_buffer
    var l_newPosition int64 = p_newPosition
    _ = l_newPosition
        return jm_position_1__hI(l_buffer, l_newPosition)
    return 0
    return 0
}
func GLUtil__m_rotateUVs_4__pADDD(this int64, p_uvs int64, p_angleDegrees int64, p_pivotU int64, p_pivotV int64) int64 {
    var l_uvs int64 = p_uvs
    _ = l_uvs
    var l_angleDegrees int64 = p_angleDegrees
    _ = l_angleDegrees
    var l_pivotU int64 = p_pivotU
    _ = l_pivotU
    var l_pivotV int64 = p_pivotV
    _ = l_pivotV
        var l_angleRad int64 = Math__s_toRadians_1(l_angleDegrees)
        _ = l_angleRad
        if (jexc != 0) {
    return 0
    }
        var l_cosA int64 = Math__s_cos_1(l_angleRad)
        _ = l_cosA
        if (jexc != 0) {
    return 0
    }
        var l_sinA int64 = Math__s_sin_1(l_angleRad)
        _ = l_sinA
        if (jexc != 0) {
    return 0
    }
        {
            var l_i int64 = 0
        _ = l_i
            var jfirst_N67646 bool = true
_ = jfirst_N67646
            for {
                if (!jfirst_N67646) {
                    l_i = ji(l_i + 2)
                }
                jfirst_N67646 = false
                if (!jt(jb(l_i < jr_alen(l_uvs)))) {
                    break
                }
            var l_u int64 = jr_aget(l_uvs, l_i)
            _ = l_u
            if (jexc != 0) {
    break
    }
            var l_v int64 = jr_aget(l_uvs, ji(l_i + 1))
            _ = l_v
            if (jexc != 0) {
    break
    }
            var l_du int64 = jd2f(jd(jf(l_u) - jf(l_pivotU)))
            _ = l_du
            var l_dv int64 = jd2f(jd(jf(l_v) - jf(l_pivotV)))
            _ = l_dv
            var l_ru int64 = jd2f(jd(jf(jd2f((jd(jf(jd(jf(l_du) * jf(l_cosA))) - jf(jd(jf(l_dv) * jf(l_sinA))))))) + jf(l_pivotU)))
            _ = l_ru
            var l_rv int64 = jd2f(jd(jf(jd2f((jd(jf(jd(jf(l_du) * jf(l_sinA))) + jf(jd(jf(l_dv) * jf(l_cosA))))))) + jf(l_pivotV)))
            _ = l_rv
            jr_aset(l_uvs, l_i, l_ru)
            if (jexc != 0) {
    break
    }
            jr_aset(l_uvs, ji(l_i + 1), l_rv)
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


// Generated Code Do Not Modify
// jpackage org.allbinary.animation

// jclass FixedPoint extends Object
// jfield FixedPoint ONE
var FixedPoint__sinit int64 = 0
var FixedPoint__sv_instance int64 = 0
func FixedPoint__sget_instance() int64 {
    FixedPoint__clinit()
    return FixedPoint__sv_instance
    return 0
}
func FixedPoint__sset_instance(v int64) int64 {
    FixedPoint__clinit()
    FixedPoint__sv_instance = v
    return v
    return 0
}
func FixedPoint__clinit() int64 {
    if (FixedPoint__sinit != 0) {
        return 0
    }
    FixedPoint__sinit = 1
    Object__clinit()
    FixedPoint__sv_instance = FixedPoint__new_0()
    return 0
    return 0
}
func FixedPoint__initFields(this int64) int64 {
    FixedPoint__uset_ONE(this, jishl(1, 16))
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func FixedPoint__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return FixedPoint__initFields(this)
    return 0
}
func FixedPoint__new_0() int64 {
    FixedPoint__clinit()
    var this int64 = jnew(jcid_FixedPoint, jsize_FixedPoint)
    _ = this
    FixedPoint__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func FixedPoint__s_getInstance_0() int64 {
    FixedPoint__clinit()
        return FixedPoint__sget_instance()
    return 0
    return 0
}
func FixedPoint__m_toFixed_1__pD__xdouble(this int64, p_val int64) int64 {
    var l_val int64 = p_val
    _ = l_val
        return jr_d2i((jd(jf(l_val) * jf(jd(65536.0)))))
    return 0
    return 0
}
func FixedPoint__m_toFixed_1__pD__xfloat(this int64, p_val int64) int64 {
    var l_val int64 = p_val
    _ = l_val
        return jr_d2i((jd2f(jd(jf(l_val) * jf(jd(65536.0))))))
    return 0
    return 0
}
func FixedPoint__m_mul_2__pII(this int64, p_a int64, p_b int64) int64 {
    var l_a int64 = p_a
    _ = l_a
    var l_b int64 = p_b
    _ = l_b
        return ji((jlshr((jlmul(l_a, l_b)), 16)))
    return 0
    return 0
}
func FixedPoint__m_div_2__pII(this int64, p_a int64, p_b int64) int64 {
    var l_a int64 = p_a
    _ = l_a
    var l_b int64 = p_b
    _ = l_b
        return ji((jldiv((jlshl((l_a), 16)), l_b)))
    return 0
    return 0
}
func FixedPoint__m_toInt_1__pI(this int64, p_fixed int64) int64 {
    var l_fixed int64 = p_fixed
    _ = l_fixed
        return jishr(l_fixed, 16)
    return 0
    return 0
}


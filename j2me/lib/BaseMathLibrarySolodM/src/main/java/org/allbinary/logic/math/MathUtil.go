// Generated Code Do Not Modify
// jpackage org.allbinary.logic.math

// jclass MathUtil extends Object
// jfield MathUtil ACCURACY
var MathUtil__sinit int64 = 0
var MathUtil__sv_instance int64 = 0
func MathUtil__sget_instance() int64 {
    MathUtil__clinit()
    return MathUtil__sv_instance
    return 0
}
func MathUtil__sset_instance(v int64) int64 {
    MathUtil__clinit()
    MathUtil__sv_instance = v
    return v
    return 0
}
func MathUtil__clinit() int64 {
    if (MathUtil__sinit != 0) {
        return 0
    }
    MathUtil__sinit = 1
    Object__clinit()
    MathUtil__sv_instance = MathUtil__new_0()
    return 0
    return 0
}
func MathUtil__initFields(this int64) int64 {
    MathUtil__uset_ACCURACY(this, 100)
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func MathUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return MathUtil__initFields(this)
    return 0
}
func MathUtil__new_0() int64 {
    MathUtil__clinit()
    var this int64 = jnew(jcid_MathUtil, jsize_MathUtil)
    _ = this
    MathUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func MathUtil__s_getInstance_0() int64 {
    MathUtil__clinit()
        return MathUtil__sget_instance()
    return 0
    return 0
}
func MathUtil__m_getTotalDigits_1__pI(this int64, p_digits int64) int64 {
    var l_digits int64 = p_digits
    _ = l_digits
        var l_total int64 = 0
        _ = l_total
        for jt(jb(l_digits > 0)) {
            l_digits = jidiv(l_digits, 10)
            l_total = ji(l_total + 1)
        }
        return l_total
    return 0
    return 0
}
func MathUtil__m_sqrt_1__pI(this int64, p_value int64) int64 {
    var l_value int64 = p_value
    _ = l_value
        if jt(jb(l_value <= 1)) {
            return l_value
        }
        var l_accumulated int64 = jishr(l_value, 1)
        _ = l_accumulated
        var l_result int64 = jishr((ji(l_accumulated + (jidiv(l_value, l_accumulated)))), 1)
        _ = l_result
        var jfirst_N66096 bool = true
_ = jfirst_N66096
        for {
            if (!jfirst_N66096 && !jt(jb(l_accumulated > l_result))) {
                break
            }
            jfirst_N66096 = false
            l_accumulated = l_result
            l_result = jishr((ji(l_accumulated + (jidiv(l_value, l_accumulated)))), 1)
        }
        return l_accumulated
    return 0
    return 0
}
func MathUtil__m_sqrtd_1__pI(this int64, p_x int64) int64 {
    var l_x int64 = p_x
    _ = l_x
        if jt(jb(l_x == 0)) {
            return jd(0.0)
        }
        if jt(jb(l_x < 0)) {
            return jd(0.0 - jf(jd(1.0)))
        }
        var l_result int64 = jl2d(l_x)
        _ = l_result
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N66452 bool = true
_ = jfirst_N66452
            for {
                if (!jfirst_N66452) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N66452 = false
                if (!jt(jb(l_index < MathUtil__uget_ACCURACY(this)))) {
                    break
                }
            l_result = jd(jf((jd(jf(l_result) + jf((jd(jf(jl2d(l_x)) / jf(l_result))))))) / jf(jd(2.0)))
            }
        }
        return l_result
    return 0
    return 0
}
func MathUtil__m_abs_1__pI(this int64, p_value int64) int64 {
    var l_value int64 = p_value
    _ = l_value
        var jif_N66654 int64 = 0
    if jt((jb(l_value < 0))) {
    jif_N66654 = ji(0 - l_value)
    } else {
    jif_N66654 = l_value
    }
    return jif_N66654
    return 0
    return 0
}
func MathUtil__m_abslong_1__pL(this int64, p_value int64) int64 {
    var l_value int64 = p_value
    _ = l_value
        var jif_N66746 int64 = 0
    if jt((jb(l_value < 0))) {
    jif_N66746 = jlneg(l_value)
    } else {
    jif_N66746 = l_value
    }
    return jif_N66746
    return 0
    return 0
}
func MathUtil__m_min_2__pII(this int64, p_value int64, p_value2 int64) int64 {
    var l_value int64 = p_value
    _ = l_value
    var l_value2 int64 = p_value2
    _ = l_value2
        var jif_N66838 int64 = 0
    if jt((jb(l_value <= l_value2))) {
    jif_N66838 = l_value
    } else {
    jif_N66838 = l_value2
    }
    return jif_N66838
    return 0
    return 0
}
func MathUtil__m_max_2__pII(this int64, p_value int64, p_value2 int64) int64 {
    var l_value int64 = p_value
    _ = l_value
    var l_value2 int64 = p_value2
    _ = l_value2
        var jif_N66942 int64 = 0
    if jt((jb(l_value >= l_value2))) {
    jif_N66942 = l_value
    } else {
    jif_N66942 = l_value2
    }
    return jif_N66942
    return 0
    return 0
}


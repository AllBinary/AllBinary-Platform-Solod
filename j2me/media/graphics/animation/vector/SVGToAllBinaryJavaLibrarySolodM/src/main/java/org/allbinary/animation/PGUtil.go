// Generated Code Do Not Modify
// jpackage org.allbinary.animation

// jclass PGUtil extends Object
var PGUtil__sinit int64 = 0
var PGUtil__sv_instance int64 = 0
func PGUtil__sget_instance() int64 {
    PGUtil__clinit()
    return PGUtil__sv_instance
    return 0
}
func PGUtil__sset_instance(v int64) int64 {
    PGUtil__clinit()
    PGUtil__sv_instance = v
    return v
    return 0
}
func PGUtil__clinit() int64 {
    if (PGUtil__sinit != 0) {
        return 0
    }
    PGUtil__sinit = 1
    Object__clinit()
    PGUtil__sv_instance = PGUtil__new_0()
    return 0
    return 0
}
func PGUtil__initFields(this int64) int64 {
    return 0
    return 0
}
func PGUtil__init_0(this int64) int64 {
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return PGUtil__initFields(this)
    return 0
}
func PGUtil__new_0() int64 {
    PGUtil__clinit()
    var this int64 = jnew(jcid_PGUtil, jsize_PGUtil)
    _ = this
    PGUtil__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func PGUtil__s_getInstance_0() int64 {
    PGUtil__clinit()
        return PGUtil__sget_instance()
    return 0
    return 0
}
func PGUtil__m_flattenCubicBezier_12__pIIIIIIIIAAAI(this int64, p_x0 int64, p_y0 int64, p_x1 int64, p_y1 int64, p_x2 int64, p_y2 int64, p_x3 int64, p_y3 int64, p_outX int64, p_outY int64, p_count int64, p_maxPoints int64) int64 {
    var l_x0 int64 = p_x0
    _ = l_x0
    var l_y0 int64 = p_y0
    _ = l_y0
    var l_x1 int64 = p_x1
    _ = l_x1
    var l_y1 int64 = p_y1
    _ = l_y1
    var l_x2 int64 = p_x2
    _ = l_x2
    var l_y2 int64 = p_y2
    _ = l_y2
    var l_x3 int64 = p_x3
    _ = l_x3
    var l_y3 int64 = p_y3
    _ = l_y3
    var l_outX int64 = p_outX
    _ = l_outX
    var l_outY int64 = p_outY
    _ = l_outY
    var l_count int64 = p_count
    _ = l_count
    var l_maxPoints int64 = p_maxPoints
    _ = l_maxPoints
        var l_fixedPoint int64 = FixedPoint__s_getInstance_0()
        _ = l_fixedPoint
        if (jexc != 0) {
    return 0
    }
        var l_steps int64 = 10
        _ = l_steps
        {
            var l_i int64 = 1
        _ = l_i
            var jfirst_N65848 bool = true
_ = jfirst_N65848
            for {
                if (!jfirst_N65848) {
                    l_i = ji(l_i + 1)
                }
                jfirst_N65848 = false
                if (!jt(jb(l_i <= l_steps))) {
                    break
                }
            var l_t int64 = jm_div_2__hII(l_fixedPoint, jm_toFixed_1__hD(l_fixedPoint, jl2d(l_i)), jm_toFixed_1__hI(l_fixedPoint, l_steps))
            _ = l_t
            if (jexc != 0) {
    break
    }
            var l_mt int64 = ji(jgetf_ONE(l_fixedPoint) - l_t)
            _ = l_mt
            var l_mt3 int64 = jm_mul_2__hII(l_fixedPoint, jm_mul_2__hII(l_fixedPoint, l_mt, l_mt), l_mt)
            _ = l_mt3
            if (jexc != 0) {
    break
    }
            var l_mt2t3 int64 = ji(3 * jm_mul_2__hII(l_fixedPoint, jm_mul_2__hII(l_fixedPoint, l_mt, l_mt), l_t))
            _ = l_mt2t3
            if (jexc != 0) {
    break
    }
            var l_mtt23 int64 = ji(3 * jm_mul_2__hII(l_fixedPoint, jm_mul_2__hII(l_fixedPoint, l_mt, l_t), l_t))
            _ = l_mtt23
            if (jexc != 0) {
    break
    }
            var l_t3 int64 = jm_mul_2__hII(l_fixedPoint, jm_mul_2__hII(l_fixedPoint, l_t, l_t), l_t)
            _ = l_t3
            if (jexc != 0) {
    break
    }
            var l_x int64 = ji(ji(ji(jm_mul_2__hII(l_fixedPoint, l_mt3, l_x0) + jm_mul_2__hII(l_fixedPoint, l_mt2t3, l_x1)) + jm_mul_2__hII(l_fixedPoint, l_mtt23, l_x2)) + jm_mul_2__hII(l_fixedPoint, l_t3, l_x3))
            _ = l_x
            if (jexc != 0) {
    break
    }
            var l_y int64 = ji(ji(ji(jm_mul_2__hII(l_fixedPoint, l_mt3, l_y0) + jm_mul_2__hII(l_fixedPoint, l_mt2t3, l_y1)) + jm_mul_2__hII(l_fixedPoint, l_mtt23, l_y2)) + jm_mul_2__hII(l_fixedPoint, l_t3, l_y3))
            _ = l_y
            if (jexc != 0) {
    break
    }
            if jt(jb(jr_aget(l_count, 0) < l_maxPoints)) {
                jr_aset(l_outX, jr_aget(l_count, 0), l_x)
                if (jexc != 0) {
    break
    }
                jr_aset(l_outY, jr_aget(l_count, 0), l_y)
                if (jexc != 0) {
    break
    }
                jr_aset(l_count, 0, ji(jr_aget(l_count, 0) + 1))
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


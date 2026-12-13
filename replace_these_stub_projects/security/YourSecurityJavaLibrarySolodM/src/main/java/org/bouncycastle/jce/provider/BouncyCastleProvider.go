// Generated Code Do Not Modify
// jpackage org.bouncycastle.jce.provider

// jclass BouncyCastleProvider extends Provider
var BouncyCastleProvider__sinit int64 = 0
var BouncyCastleProvider__sv_info int64 = 0
func BouncyCastleProvider__sget_info() int64 {
    BouncyCastleProvider__clinit()
    return BouncyCastleProvider__sv_info
    return 0
}
func BouncyCastleProvider__sset_info(v int64) int64 {
    BouncyCastleProvider__clinit()
    BouncyCastleProvider__sv_info = v
    return v
    return 0
}
var BouncyCastleProvider__sv_PROVIDER_NAME int64 = 0
func BouncyCastleProvider__sget_PROVIDER_NAME() int64 {
    BouncyCastleProvider__clinit()
    return BouncyCastleProvider__sv_PROVIDER_NAME
    return 0
}
func BouncyCastleProvider__sset_PROVIDER_NAME(v int64) int64 {
    BouncyCastleProvider__clinit()
    BouncyCastleProvider__sv_PROVIDER_NAME = v
    return v
    return 0
}
func BouncyCastleProvider__clinit() int64 {
    if (BouncyCastleProvider__sinit != 0) {
        return 0
    }
    BouncyCastleProvider__sinit = 1
    Provider__clinit()
    BouncyCastleProvider__sv_info = jr_literal(&jls_84ca5f2b3a18, "BouncyCastle Security Provider v1.41")
    BouncyCastleProvider__sv_PROVIDER_NAME = jr_literal(&jls_9668677ee221, "BC")
    return 0
    return 0
}
func BouncyCastleProvider__initFields(this int64) int64 {
    return 0
    return 0
}
func BouncyCastleProvider__init_0(this int64) int64 {
        Provider__init_3(this, BouncyCastleProvider__sget_PROVIDER_NAME(), jd(1.41), BouncyCastleProvider__sget_info())
        if (jexc != 0) {
    return 0
    }
        BouncyCastleProvider__initFields(this)
    return 0
    return 0
}
func BouncyCastleProvider__new_0() int64 {
    BouncyCastleProvider__clinit()
    var this int64 = jnew(jcid_BouncyCastleProvider, jsize_BouncyCastleProvider)
    _ = this
    BouncyCastleProvider__init_0(this)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BouncyCastleProvider__m_setParameter_2__pSO(this int64, p_parameterName int64, p_parameter int64) int64 {
    var l_parameterName int64 = p_parameterName
    _ = l_parameterName
    var l_parameter int64 = p_parameter
    _ = l_parameter
    return 0
    return 0
}
var jls_84ca5f2b3a18 int64 = 0
var jls_9668677ee221 int64 = 0


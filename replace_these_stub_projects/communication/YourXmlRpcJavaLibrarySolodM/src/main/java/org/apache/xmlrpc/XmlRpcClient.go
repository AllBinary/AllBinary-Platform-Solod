// Generated Code Do Not Modify
// jpackage org.apache.xmlrpc

// jclass XmlRpcClient extends Object implements XmlRpcHandler
// jfield XmlRpcClient url
var XmlRpcClient__sinit int64 = 0
func XmlRpcClient__clinit() int64 {
    if (XmlRpcClient__sinit != 0) {
        return 0
    }
    XmlRpcClient__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func XmlRpcClient__initFields(this int64) int64 {
    return 0
    return 0
}
func XmlRpcClient__init_1(this int64, p_url int64) int64 {
    var l_url int64 = p_url
    _ = l_url
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    XmlRpcClient__initFields(this)
        XmlRpcClient__uset_url(this, URL__new_1(l_url))
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func XmlRpcClient__new_1(p_url int64) int64 {
    XmlRpcClient__clinit()
    var this int64 = jnew(jcid_XmlRpcClient, jsize_XmlRpcClient)
    _ = this
    XmlRpcClient__init_1(this, p_url)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func XmlRpcClient__m_getURL_0(this int64) int64 {
        return XmlRpcClient__uget_url(this)
    return 0
    return 0
}
func XmlRpcClient__m_setBasicAuthentication_2__pSS(this int64, p_user int64, p_password int64) int64 {
    var l_user int64 = p_user
    _ = l_user
    var l_password int64 = p_password
    _ = l_password
    return 0
    return 0
}
func XmlRpcClient__m_execute_2__pSO(this int64, p_method int64, p_params int64) int64 {
    var l_method int64 = p_method
    _ = l_method
    var l_params int64 = p_params
    _ = l_params
        return jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    return 0
    return 0
}
func XmlRpcClient__m_executeWithCrypt_3__pSOO(this int64, p_method int64, p_params int64, p_cryptInterface int64) int64 {
    var l_method int64 = p_method
    _ = l_method
    var l_params int64 = p_params
    _ = l_params
    var l_cryptInterface int64 = p_cryptInterface
    _ = l_cryptInterface
        return jgetf_NULL_OBJECT(NullUtil__s_getInstance_0())
    return 0
    return 0
}


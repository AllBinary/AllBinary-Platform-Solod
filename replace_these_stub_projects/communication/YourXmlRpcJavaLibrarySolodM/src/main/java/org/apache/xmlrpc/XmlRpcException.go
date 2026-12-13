// Generated Code Do Not Modify
// jpackage org.apache.xmlrpc

// jclass XmlRpcException extends Exception
var XmlRpcException__sinit int64 = 0
func XmlRpcException__clinit() int64 {
    if (XmlRpcException__sinit != 0) {
        return 0
    }
    XmlRpcException__sinit = 1
    Exception__clinit()
    return 0
    return 0
}
func XmlRpcException__initFields(this int64) int64 {
    return 0
    return 0
}
func XmlRpcException__init_2(this int64, p_code int64, p_message int64) int64 {
    var l_code int64 = p_code
    _ = l_code
    var l_message int64 = p_message
    _ = l_message
        Exception__init_1(this, l_message)
        if (jexc != 0) {
    return 0
    }
        XmlRpcException__initFields(this)
    return 0
    return 0
}
func XmlRpcException__new_2(p_code int64, p_message int64) int64 {
    XmlRpcException__clinit()
    var this int64 = jnew(jcid_XmlRpcException, jsize_XmlRpcException)
    _ = this
    XmlRpcException__init_2(this, p_code, p_message)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}


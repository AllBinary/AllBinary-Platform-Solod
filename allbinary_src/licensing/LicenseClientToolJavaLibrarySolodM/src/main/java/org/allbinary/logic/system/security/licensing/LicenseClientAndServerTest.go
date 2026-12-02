//
// *
// * AllBinary Open License Version 1
// * Copyright (c) 2011 AllBinary
// * 
// * By agreeing to this license you and any business entity you represent are
// * legally bound to the AllBinary Open License Version 1 legal agreement.
// * 
// * You may obtain the AllBinary Open License Version 1 legal agreement from
// * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// * 
// * Created By: Travis Berthelot
// *  
// 
// Generated Code Do Not Modify
// jpackage org.allbinary.logic.system.security.licensing
// jclass LicenseClientAndServerTest extends Object
// jfield LicenseClientAndServerTest logUtil vector
var LicenseClientAndServerTest__sinit int64 = 0
func LicenseClientAndServerTest__clinit() int64 {
	if (LicenseClientAndServerTest__sinit != 0) {
		return 0
	}
	LicenseClientAndServerTest__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func LicenseClientAndServerTest__initFields(this int64) int64 {
	LicenseClientAndServerTest__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	LicenseClientAndServerTest__uset_vector(this, BasicArrayListD__new_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LicenseClientAndServerTest__init_1(this int64, p_options int64) int64 {
	var l_options int64 = p_options
	_ = l_options
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	LicenseClientAndServerTest__initFields(this)
	jm_setFilePath_1__hS(LicenseInitInfoUtil__s_getInstance_0(), jr_concat(PrintLicenseInitInfo__sget_PATH(), jgetf_INIT_PATH(PATH_GLOBALS__s_getInstance_0())))
	if (jexc != 0) {
		return 0
	}
	{
		var l_index int64 = 1
		_ = l_index
		var jfirst_N69582 bool = true
		_ = jfirst_N69582
		for {
			if (!jfirst_N69582) {
				l_index = ji((l_index + 1))
			}
			jfirst_N69582 = false
			if (!jt(jb((l_index < jr_alen(l_options))))) {
				break
			}
			jm_add_1__hS(LicenseClientAndServerTest__uget_vector(this), jr_aget(l_options, l_index))
			if (jexc != 0) {
				break
			}
		}
	}
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jr_alen(l_options) < 2))) {
		var l_file int64 = File__new_1(jr_concat(PrintLicenseInitInfo__sget_PATH(), jr_literal(&jls_b81e7f8cc15a, "testlicenseservers.txt")))
		_ = l_file
		if (jexc != 0) {
			return 0
		}
		var l_reader int64 = FileReader__new_1(l_file)
		_ = l_reader
		if (jexc != 0) {
			return 0
		}
		var l_lineNumberReader int64 = LineNumberReader__new_1(l_reader)
		_ = l_lineNumberReader
		if (jexc != 0) {
			return 0
		}
		for jt(jm_ready_0(l_lineNumberReader)) {
			jm_add_1__hU(LicenseClientAndServerTest__uget_vector(this), jm_readLine_0(l_lineNumberReader))
			if (jexc != 0) {
				break
			}
		}
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func LicenseClientAndServerTest__new_1(p_options int64) int64 {
	LicenseClientAndServerTest__clinit()
	var this int64 = jnew(jcid_LicenseClientAndServerTest, jsize_LicenseClientAndServerTest)
	_ = this
	LicenseClientAndServerTest__init_1(this, p_options)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func LicenseClientAndServerTest__m_test_0(this int64) int64 {
	var l_stringBuffer int64 = StringMaker__new_0()
	_ = l_stringBuffer
	if (jexc != 0) {
		return 0
	}
	for {
		var l_list int64 = BasicArrayListD__new_0()
		_ = l_list
		if (jexc != 0) {
			break
		}
		var l_TESTING int64 = jr_literal(&jls_910a235d10f2, "Testing with new licence:<br/>")
		_ = l_TESTING
		var l_PROCESSING int64 = jr_literal(&jls_afb01f327ee8, "Processing: <br/>")
		_ = l_PROCESSING
		var l_END int64 = jr_literal(&jls_f727e6f6a2b0, "<br/>End<br/>")
		_ = l_END
		var l_RESULT int64 = jr_literal(&jls_effe77f0b81e, "Test Result: ")
		_ = l_RESULT
		var l_size int64 = jm_size_0(LicenseClientAndServerTest__uget_vector(this))
		_ = l_size
		if (jexc != 0) {
			break
		}
		{
			var l_index int64 = 0
			_ = l_index
			var jfirst_N70331 bool = true
			_ = jfirst_N70331
			for {
				if (!jfirst_N70331) {
					l_index = ji((l_index + 1))
				}
				jfirst_N70331 = false
				if (!jt(jb((l_index < l_size)))) {
					break
				}
				jm_append_1__hS(l_stringBuffer, l_TESTING)
				if (jexc != 0) {
					break
				}
				var l_serverName int64 = jm_get_1__hI(LicenseClientAndServerTest__uget_vector(this), l_index)
				_ = l_serverName
				if (jexc != 0) {
					break
				}
				for {
					var l_licenseInitInfo int64 = LicenseInitInfo__new_0()
					_ = l_licenseInitInfo
					if (jexc != 0) {
						break
					}
					jm_addServer_1__hS(l_licenseInitInfo, l_serverName)
					if (jexc != 0) {
						break
					}
					jm_write_1__hO(LicenseInitInfoUtil__s_getInstance_0(), l_licenseInitInfo)
					if (jexc != 0) {
						break
					}
					var l_abeClientInformation int64 = AbeClientInformationInterfaceFactory__s_getInstance_0()
					_ = l_abeClientInformation
					if (jexc != 0) {
						break
					}
					var l_xmlRpcAbeLicenseClient int64 = XmlRpcAbeLicenseRetrievalClient__new_1(l_abeClientInformation)
					_ = l_xmlRpcAbeLicenseClient
					if (jexc != 0) {
						break
					}
					var l_abeLicenseInterface int64 = jm_get_1__hN(l_xmlRpcAbeLicenseClient, 0)
					_ = l_abeLicenseInterface
					if (jexc != 0) {
						break
					}
					if jt(jb((l_abeLicenseInterface != 0))) {
						jm_append_1__hS(l_stringBuffer, l_PROCESSING)
						if (jexc != 0) {
							break
						}
						jm_append_1__hS(l_stringBuffer, jm_toString_0(l_abeLicenseInterface))
						if (jexc != 0) {
							break
						}
					}
					jm_append_1__hS(l_stringBuffer, l_END)
					if (jexc != 0) {
						break
					}
					jm_putF_3__hSOS(LicenseClientAndServerTest__uget_logUtil(this), jr_concat(l_RESULT, jm_toString_0(l_stringBuffer)), this, jr_literal(&jls_303b5c898860, "test"))
					if (jexc != 0) {
						break
					}
					jm_delete_2__hII(l_stringBuffer, 0, jm_length_0(l_stringBuffer))
					if (jexc != 0) {
						break
					}
					break
				}
				if ((jexc != 0) && (jr_catch(jcid_Exception))) {
					var l_e int64 = jexc
					_ = l_e
					jexc = 0
					jm_add_1__hS(l_list, l_serverName)
					if (jexc != 0) {
						break
					}
					jm_put_4__hSOSU(LicenseClientAndServerTest__uget_logUtil(this), jr_concat(jr_literal(&jls_1eadbf0badc3, "Test Error: "), jm_toString_0(l_stringBuffer)), this, jr_literal(&jls_303b5c898860, "test"), l_e)
					if (jexc != 0) {
						break
					}
				}
				if (jexc != 0) {
					break
				}
			}
		}
		if (jexc != 0) {
			break
		}
		jm_putF_3__hSOS(LicenseClientAndServerTest__uget_logUtil(this), jr_concat(jr_concat(jr_concat(jr_literal(&jls_354619ccb5f1, "Total Servers Failed: "), jr_strOfLong(jm_size_0(l_list))), jr_literal(&jls_09ae4ce6d30e, " Failed Servers: ")), jm_toString_0(l_list)), this, jr_literal(&jls_303b5c898860, "test"))
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		jm_put_4__hSOSU(LicenseClientAndServerTest__uget_logUtil(this), jr_concat(jr_literal(&jls_1eadbf0badc3, "Test Error: "), jm_toString_0(l_stringBuffer)), this, jr_literal(&jls_303b5c898860, "test"), l_e)
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LicenseClientAndServerTest__s_main_1__pA(p_args int64) int64 {
	LicenseClientAndServerTest__clinit()
	var l_args int64 = p_args
	_ = l_args
	for {
		var l_licensingTest int64 = LicenseClientAndServerTest__new_1(l_args)
		_ = l_licensingTest
		if (jexc != 0) {
			break
		}
		jm_test_0(l_licensingTest)
		if (jexc != 0) {
			break
		}
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		var l_logUtil int64 = LogUtil__s_getInstance_0()
		_ = l_logUtil
		if (jexc != 0) {
			return 0
		}
		jm_put_4__hSSSU(l_logUtil, jgetf_EXCEPTION(CommonStrings__s_getInstance_0()), jr_literal(&jls_9a38c8a23675, "main()"), jr_literal(&jls_9a38c8a23675, "main()"), l_e)
		if (jexc != 0) {
			return 0
		}
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
var jls_b81e7f8cc15a int64 = 0
var jls_910a235d10f2 int64 = 0
var jls_afb01f327ee8 int64 = 0
var jls_f727e6f6a2b0 int64 = 0
var jls_effe77f0b81e int64 = 0
var jls_303b5c898860 int64 = 0
var jls_1eadbf0badc3 int64 = 0
var jls_354619ccb5f1 int64 = 0
var jls_09ae4ce6d30e int64 = 0
var jls_9a38c8a23675 int64 = 0


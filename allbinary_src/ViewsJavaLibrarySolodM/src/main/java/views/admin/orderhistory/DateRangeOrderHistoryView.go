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
// jpackage views.admin.orderhistory
// jclass DateRangeOrderHistoryView extends HttpStoreComponentView implements ValidationComponentInterface DomNodeInterface
// jfield DateRangeOrderHistoryView logUtil VIEWALLORDERS VIEWORDERSINLASTHOUR VIEWORDERSINLASTDAY VIEWORDERSINLASTWEEK VIEWORDERSINLAST30DAYS request shipped partiallyShipped processing preprocessing cancelled dateType toDate fromDate fromYear fromMonth fromDay fromHour toYear toMonth toDay toHour command ON MAXLEN
var DateRangeOrderHistoryView__sinit int64 = 0
func DateRangeOrderHistoryView__clinit() int64 {
	if (DateRangeOrderHistoryView__sinit != 0) {
		return 0
	}
	DateRangeOrderHistoryView__sinit = 1
	HttpStoreComponentView__clinit()
	return 0
	return 0
}
func DateRangeOrderHistoryView__initFields(this int64) int64 {
	DateRangeOrderHistoryView__uset_logUtil(this, LogUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	DateRangeOrderHistoryView__uset_VIEWALLORDERS(this, jr_literal(&jls_926c22f53407, "View All"))
	if (jexc != 0) {
		return 0
	}
	DateRangeOrderHistoryView__uset_VIEWORDERSINLASTHOUR(this, jr_literal(&jls_91566da6f902, "Last Hour"))
	if (jexc != 0) {
		return 0
	}
	DateRangeOrderHistoryView__uset_VIEWORDERSINLASTDAY(this, jr_literal(&jls_e528626175ac, "Last Day"))
	if (jexc != 0) {
		return 0
	}
	DateRangeOrderHistoryView__uset_VIEWORDERSINLASTWEEK(this, jr_literal(&jls_c912857a3b24, "Last Week"))
	if (jexc != 0) {
		return 0
	}
	DateRangeOrderHistoryView__uset_VIEWORDERSINLAST30DAYS(this, jr_literal(&jls_5592f8e4c5a0, "30 Days"))
	if (jexc != 0) {
		return 0
	}
	DateRangeOrderHistoryView__uset_ON(this, jr_literal(&jls_2474562e354c, "on"))
	if (jexc != 0) {
		return 0
	}
	DateRangeOrderHistoryView__uset_MAXLEN(this, 15)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DateRangeOrderHistoryView__init_1(this int64, p_transformInfoInterface int64) int64 {
	var l_transformInfoInterface int64 = p_transformInfoInterface
	_ = l_transformInfoInterface
	HttpStoreComponentView__init_1(this, l_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	DateRangeOrderHistoryView__initFields(this)
	DateRangeOrderHistoryView__uset_request(this, jm_getRequest_0(jm_getPageContext_0(this)))
	if (jexc != 0) {
		return 0
	}
	jm_getFormData_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DateRangeOrderHistoryView__new_1(p_transformInfoInterface int64) int64 {
	DateRangeOrderHistoryView__clinit()
	var this int64 = jnew(jcid_DateRangeOrderHistoryView, jsize_DateRangeOrderHistoryView)
	_ = this
	DateRangeOrderHistoryView__init_1(this, p_transformInfoInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func DateRangeOrderHistoryView__m_getFormData_0(this int64) int64 {
	DateRangeOrderHistoryView__uset_dateType(this, jm_getParameter_1__hS(DateRangeOrderHistoryView__uget_request(this), OrderHistoryData__sget_DATETYPE()))
	if (jexc != 0) {
		return 0
	}
	DateRangeOrderHistoryView__uset_preprocessing(this, jm_getParameter_1__hS(DateRangeOrderHistoryView__uget_request(this), OrderHistoryData__sget_PREPROCESSINGNAME()))
	if (jexc != 0) {
		return 0
	}
	DateRangeOrderHistoryView__uset_shipped(this, jm_getParameter_1__hS(DateRangeOrderHistoryView__uget_request(this), OrderHistoryData__sget_SHIPPEDNAME()))
	if (jexc != 0) {
		return 0
	}
	DateRangeOrderHistoryView__uset_partiallyShipped(this, jm_getParameter_1__hS(DateRangeOrderHistoryView__uget_request(this), OrderHistoryData__sget_PARTIALLYSHIPPEDNAME()))
	if (jexc != 0) {
		return 0
	}
	DateRangeOrderHistoryView__uset_processing(this, jm_getParameter_1__hS(DateRangeOrderHistoryView__uget_request(this), OrderHistoryData__sget_PROCESSINGNAME()))
	if (jexc != 0) {
		return 0
	}
	DateRangeOrderHistoryView__uset_cancelled(this, jm_getParameter_1__hS(DateRangeOrderHistoryView__uget_request(this), OrderHistoryData__sget_CANCELLEDNAME()))
	if (jexc != 0) {
		return 0
	}
	DateRangeOrderHistoryView__uset_fromYear(this, jm_getParameter_1__hS(DateRangeOrderHistoryView__uget_request(this), OrderHistoryData__sget_FROMYEAR()))
	if (jexc != 0) {
		return 0
	}
	DateRangeOrderHistoryView__uset_fromMonth(this, jm_getParameter_1__hS(DateRangeOrderHistoryView__uget_request(this), OrderHistoryData__sget_FROMMONTH()))
	if (jexc != 0) {
		return 0
	}
	DateRangeOrderHistoryView__uset_fromDay(this, jm_getParameter_1__hS(DateRangeOrderHistoryView__uget_request(this), OrderHistoryData__sget_FROMDAY()))
	if (jexc != 0) {
		return 0
	}
	DateRangeOrderHistoryView__uset_fromHour(this, jm_getParameter_1__hS(DateRangeOrderHistoryView__uget_request(this), OrderHistoryData__sget_FROMHOUR()))
	if (jexc != 0) {
		return 0
	}
	DateRangeOrderHistoryView__uset_toYear(this, jm_getParameter_1__hS(DateRangeOrderHistoryView__uget_request(this), OrderHistoryData__sget_TOYEAR()))
	if (jexc != 0) {
		return 0
	}
	DateRangeOrderHistoryView__uset_toMonth(this, jm_getParameter_1__hS(DateRangeOrderHistoryView__uget_request(this), OrderHistoryData__sget_TOMONTH()))
	if (jexc != 0) {
		return 0
	}
	DateRangeOrderHistoryView__uset_toDay(this, jm_getParameter_1__hS(DateRangeOrderHistoryView__uget_request(this), OrderHistoryData__sget_TODAY()))
	if (jexc != 0) {
		return 0
	}
	DateRangeOrderHistoryView__uset_toHour(this, jm_getParameter_1__hS(DateRangeOrderHistoryView__uget_request(this), OrderHistoryData__sget_TOHOUR()))
	if (jexc != 0) {
		return 0
	}
	DateRangeOrderHistoryView__uset_command(this, jm_getParameter_1__hS(DateRangeOrderHistoryView__uget_request(this), GLOBALS2__sget_ADMINCOMMAND()))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DateRangeOrderHistoryView__m_addDomNodeInterfaces_0(this int64) int64 {
	jm_addDomNodeInterface_1__hO(this, this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DateRangeOrderHistoryView__m_view_0(this int64) int64 {
	for {
		jm_addDomNodeInterfaces_0(this)
		if (jexc != 0) {
			break
		}
		return HttpStoreComponentView__m_view_0(this)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_TAGHELPERERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(DateRangeOrderHistoryView__uget_logUtil(this), jgetf_EXCEPTION(DateRangeOrderHistoryView__uget_commonStrings(this)), this, jr_literal(&jls_31561f353a43, "view()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		jthrow(l_e)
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
func DateRangeOrderHistoryView__m_toXmlNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	for {
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_7ace6ba66eb2, "Attempt to View orders in (fromDate="))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, DateRangeOrderHistoryView__uget_fromDate(this))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_bd603cb7a021, ",toDate="))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, DateRangeOrderHistoryView__uget_toDate(this))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_d80fdc9fd465, ") and status"))
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(DateRangeOrderHistoryView__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jr_literal(&jls_083325d7625d, "view"))
			if (jexc != 0) {
				break
			}
		}
		var l_node int64 = jm_createElement_1__hS(l_document, OrderData__sget_ORDERS())
		_ = l_node
		if (jexc != 0) {
			break
		}
		if jt(jb((jt(jb((DateRangeOrderHistoryView__uget_preprocessing(this) != 0))) && jt(jb((jm_compareTo_1__hS(DateRangeOrderHistoryView__uget_preprocessing(this), DateRangeOrderHistoryView__uget_ON(this)) == 0)))))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(DateRangeOrderHistoryView__uget_logUtil(this), jr_literal(&jls_8cc867d01e4d, "Adding Preprocessing Orders"), this, jr_literal(&jls_8cdc0846775d, "toXmlNode"))
				if (jexc != 0) {
					break
				}
			}
			var l_orderHistoryVector int64 = jm_getOrders_3__hSSS(OrderHistoryEntityFactory__s_getInstance_0(), OrderHistoryData__sget_PREPROCESSING(), DateRangeOrderHistoryView__uget_fromDate(this), DateRangeOrderHistoryView__uget_toDate(this))
			_ = l_orderHistoryVector
			if (jexc != 0) {
				break
			}
			var l_size int64 = jm_size_0(l_orderHistoryVector)
			_ = l_size
			if (jexc != 0) {
				break
			}
			{
				var l_index int64 = 0
				_ = l_index
				var jfirst_N77399 bool = true
				_ = jfirst_N77399
				for {
					if (!jfirst_N77399) {
						l_index = ji((l_index + 1))
					}
					jfirst_N77399 = false
					if (!jt(jb((l_index < l_size)))) {
						break
					}
					var l_orderHistory int64 = jm_get_1__hI(l_orderHistoryVector, l_index)
					_ = l_orderHistory
					if (jexc != 0) {
						break
					}
					jm_appendChild_1__hU(l_node, jm_toXmlNode_1__hO(l_orderHistory, l_document))
					if (jexc != 0) {
						break
					}
				}
			}
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jt(jb((DateRangeOrderHistoryView__uget_shipped(this) != 0))) && jt(jb((jm_compareTo_1__hS(DateRangeOrderHistoryView__uget_shipped(this), DateRangeOrderHistoryView__uget_ON(this)) == 0)))))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(DateRangeOrderHistoryView__uget_logUtil(this), jr_literal(&jls_d19c8109942b, "Adding Shipped Orders"), this, jr_literal(&jls_8cdc0846775d, "toXmlNode"))
				if (jexc != 0) {
					break
				}
			}
			var l_orderHistoryVector int64 = jm_getOrders_3__hSSS(OrderHistoryEntityFactory__s_getInstance_0(), OrderHistoryData__sget_SHIPPED(), DateRangeOrderHistoryView__uget_fromDate(this), DateRangeOrderHistoryView__uget_toDate(this))
			_ = l_orderHistoryVector
			if (jexc != 0) {
				break
			}
			var l_size int64 = jm_size_0(l_orderHistoryVector)
			_ = l_size
			if (jexc != 0) {
				break
			}
			{
				var l_index int64 = 0
				_ = l_index
				var jfirst_N77901 bool = true
				_ = jfirst_N77901
				for {
					if (!jfirst_N77901) {
						l_index = ji((l_index + 1))
					}
					jfirst_N77901 = false
					if (!jt(jb((l_index < l_size)))) {
						break
					}
					var l_orderHistory int64 = jm_get_1__hI(l_orderHistoryVector, l_index)
					_ = l_orderHistory
					if (jexc != 0) {
						break
					}
					jm_appendChild_1__hU(l_node, jm_toXmlNode_1__hO(l_orderHistory, l_document))
					if (jexc != 0) {
						break
					}
				}
			}
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jt(jb((DateRangeOrderHistoryView__uget_partiallyShipped(this) != 0))) && jt(jb((jm_compareTo_1__hS(DateRangeOrderHistoryView__uget_partiallyShipped(this), DateRangeOrderHistoryView__uget_ON(this)) == 0)))))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(DateRangeOrderHistoryView__uget_logUtil(this), jr_literal(&jls_ba46cadd7ad4, "Adding Partially Shipped Orders"), this, jr_literal(&jls_13baa511088c, "toDomNode"))
				if (jexc != 0) {
					break
				}
			}
			var l_orderHistoryVector int64 = jm_getOrders_3__hSSS(OrderHistoryEntityFactory__s_getInstance_0(), OrderHistoryData__sget_PARTIALLYSHIPPED(), DateRangeOrderHistoryView__uget_fromDate(this), DateRangeOrderHistoryView__uget_toDate(this))
			_ = l_orderHistoryVector
			if (jexc != 0) {
				break
			}
			var l_size int64 = jm_size_0(l_orderHistoryVector)
			_ = l_size
			if (jexc != 0) {
				break
			}
			{
				var l_index int64 = 0
				_ = l_index
				var jfirst_N78399 bool = true
				_ = jfirst_N78399
				for {
					if (!jfirst_N78399) {
						l_index = ji((l_index + 1))
					}
					jfirst_N78399 = false
					if (!jt(jb((l_index < l_size)))) {
						break
					}
					var l_orderHistory int64 = jm_get_1__hI(l_orderHistoryVector, l_index)
					_ = l_orderHistory
					if (jexc != 0) {
						break
					}
					jm_appendChild_1__hU(l_node, jm_toXmlNode_1__hO(l_orderHistory, l_document))
					if (jexc != 0) {
						break
					}
				}
			}
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jt(jb((DateRangeOrderHistoryView__uget_processing(this) != 0))) && jt(jb((jm_compareTo_1__hS(DateRangeOrderHistoryView__uget_processing(this), DateRangeOrderHistoryView__uget_ON(this)) == 0)))))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(DateRangeOrderHistoryView__uget_logUtil(this), jr_literal(&jls_039f215b747e, "Adding Processing Orders"), this, jr_literal(&jls_8cdc0846775d, "toXmlNode"))
				if (jexc != 0) {
					break
				}
			}
			var l_orderHistoryVector int64 = jm_getOrders_3__hSSS(OrderHistoryEntityFactory__s_getInstance_0(), OrderHistoryData__sget_PROCESSING(), DateRangeOrderHistoryView__uget_fromDate(this), DateRangeOrderHistoryView__uget_toDate(this))
			_ = l_orderHistoryVector
			if (jexc != 0) {
				break
			}
			var l_size int64 = jm_size_0(l_orderHistoryVector)
			_ = l_size
			if (jexc != 0) {
				break
			}
			{
				var l_index int64 = 0
				_ = l_index
				var jfirst_N78897 bool = true
				_ = jfirst_N78897
				for {
					if (!jfirst_N78897) {
						l_index = ji((l_index + 1))
					}
					jfirst_N78897 = false
					if (!jt(jb((l_index < l_size)))) {
						break
					}
					var l_orderHistory int64 = jm_get_1__hI(l_orderHistoryVector, l_index)
					_ = l_orderHistory
					if (jexc != 0) {
						break
					}
					jm_appendChild_1__hU(l_node, jm_toXmlNode_1__hO(l_orderHistory, l_document))
					if (jexc != 0) {
						break
					}
				}
			}
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jt(jb((DateRangeOrderHistoryView__uget_cancelled(this) != 0))) && jt(jb((jm_compareTo_1__hS(DateRangeOrderHistoryView__uget_cancelled(this), DateRangeOrderHistoryView__uget_ON(this)) == 0)))))) {
			if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
				jm_putF_3__hSOS(DateRangeOrderHistoryView__uget_logUtil(this), jr_literal(&jls_a32cde6fee50, "Adding Cancelled Orders"), this, jr_literal(&jls_083325d7625d, "view"))
				if (jexc != 0) {
					break
				}
			}
			var l_orderHistoryVector int64 = jm_getOrders_3__hSSS(OrderHistoryEntityFactory__s_getInstance_0(), OrderHistoryData__sget_CANCELLED(), DateRangeOrderHistoryView__uget_fromDate(this), DateRangeOrderHistoryView__uget_toDate(this))
			_ = l_orderHistoryVector
			if (jexc != 0) {
				break
			}
			var l_size int64 = jm_size_0(l_orderHistoryVector)
			_ = l_size
			if (jexc != 0) {
				break
			}
			{
				var l_index int64 = 0
				_ = l_index
				var jfirst_N79395 bool = true
				_ = jfirst_N79395
				for {
					if (!jfirst_N79395) {
						l_index = ji((l_index + 1))
					}
					jfirst_N79395 = false
					if (!jt(jb((l_index < l_size)))) {
						break
					}
					var l_orderHistory int64 = jm_get_1__hI(l_orderHistoryVector, l_index)
					_ = l_orderHistory
					if (jexc != 0) {
						break
					}
					jm_appendChild_1__hU(l_node, jm_toXmlNode_1__hO(l_orderHistory, l_document))
					if (jexc != 0) {
						break
					}
				}
			}
			if (jexc != 0) {
				break
			}
		}
		jm_appendChild_1__hU(l_node, ModDomHelper__s_createNameValueNodes_3__hOSS(l_document, OrderHistoryData__sget_PREPROCESSINGNAME(), OrderHistoryData__sget_PREPROCESSING()))
		if (jexc != 0) {
			break
		}
		jm_appendChild_1__hU(l_node, ModDomHelper__s_createNameValueNodes_3__hOSS(l_document, OrderHistoryData__sget_PROCESSINGNAME(), OrderHistoryData__sget_PROCESSING()))
		if (jexc != 0) {
			break
		}
		jm_appendChild_1__hU(l_node, ModDomHelper__s_createNameValueNodes_3__hOSS(l_document, OrderHistoryData__sget_CANCELLEDNAME(), OrderHistoryData__sget_CANCELLED()))
		if (jexc != 0) {
			break
		}
		jm_appendChild_1__hU(l_node, ModDomHelper__s_createNameValueNodes_3__hOSS(l_document, OrderHistoryData__sget_PARTIALLYSHIPPEDNAME(), OrderHistoryData__sget_PARTIALLYSHIPPED()))
		if (jexc != 0) {
			break
		}
		jm_appendChild_1__hU(l_node, ModDomHelper__s_createNameValueNodes_3__hOSS(l_document, OrderHistoryData__sget_SHIPPEDNAME(), OrderHistoryData__sget_SHIPPED()))
		if (jexc != 0) {
			break
		}
		jm_appendChild_1__hU(l_node, ModDomHelper__s_createNameValueNodes_3__hOSU(l_document, GLOBALS2__sget_VIEWNAME(), GLOBALS2__sget_VIEW()))
		if (jexc != 0) {
			break
		}
		return l_node
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_XSLLOGGINGERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(DateRangeOrderHistoryView__uget_logUtil(this), jgetf_FAILURE(DateRangeOrderHistoryView__uget_commonStrings(this)), this, jr_literal(&jls_8cdc0846775d, "toXmlNode"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DateRangeOrderHistoryView__m_isValid_0(this int64) int64 {
	for {
		var l_isValid int64 = 1
		_ = l_isValid
		if jt(jb((jt(jb((DateRangeOrderHistoryView__uget_dateType(this) == 0))) || jt((jb((jt(jb((jm_compareTo_1__hS(DateRangeOrderHistoryView__uget_dateType(this), OrderHistoryData__sget_TYPELONG()) != 0))) && jt(jb((jm_compareTo_1__hS(DateRangeOrderHistoryView__uget_dateType(this), OrderHistoryData__sget_TYPECAESAR()) != 0)))))))))) {
			l_isValid = 0
		}
		if jt(jb((DateRangeOrderHistoryView__uget_dateType(this) != 0))) {
			if jt(jb((jm_compareTo_1__hS(DateRangeOrderHistoryView__uget_dateType(this), OrderHistoryData__sget_TYPELONG()) == 0))) {
				var l_calendar int64 = Calendar__s_getInstance_0()
				_ = l_calendar
				if (jexc != 0) {
					break
				}
				var l_currentTime int64 = jm_getTimeInMillis_0(l_calendar)
				_ = l_currentTime
				if (jexc != 0) {
					break
				}
				var l_rangeDate int64 = jgetf_EMPTY_STRING(StringUtil__s_getInstance_0())
				_ = l_rangeDate
				if (jexc != 0) {
					break
				}
				if jt(jb((jm_compareTo_1__hS(DateRangeOrderHistoryView__uget_command(this), DateRangeOrderHistoryView__uget_VIEWORDERSINLASTHOUR(this)) == 0))) {
					var l_oneHour int64 = jlmul(jlmul(60, 60), 1000)
					_ = l_oneHour
					l_rangeDate = jm_toString_0(Long__new_1(l_oneHour))
					if (jexc != 0) {
						break
					}
				} else if jt(jb((jm_compareTo_1__hS(DateRangeOrderHistoryView__uget_command(this), DateRangeOrderHistoryView__uget_VIEWORDERSINLASTDAY(this)) == 0))) {
					var l_oneDay int64 = jlmul(jlmul(jlmul(24, 60), 60), 1000)
					_ = l_oneDay
					l_rangeDate = jm_toString_0(Long__new_1(l_oneDay))
					if (jexc != 0) {
						break
					}
				} else if jt(jb((jm_compareTo_1__hS(DateRangeOrderHistoryView__uget_command(this), DateRangeOrderHistoryView__uget_VIEWORDERSINLASTWEEK(this)) == 0))) {
					var l_oneWeek int64 = jlmul(jlmul(jlmul(jlmul(7, 24), 60), 60), 1000)
					_ = l_oneWeek
					l_rangeDate = jm_toString_0(Long__new_1(l_oneWeek))
					if (jexc != 0) {
						break
					}
				} else if jt(jb((jm_compareTo_1__hS(DateRangeOrderHistoryView__uget_command(this), DateRangeOrderHistoryView__uget_VIEWORDERSINLAST30DAYS(this)) == 0))) {
					var l_thirtyDays int64 = jlmul(jlmul(jlmul(jlmul(30, 24), 60), 60), 1000)
					_ = l_thirtyDays
					l_rangeDate = jm_toString_0(Long__new_1(l_thirtyDays))
					if (jexc != 0) {
						break
					}
				} else if jt(jb((jm_compareTo_1__hS(DateRangeOrderHistoryView__uget_command(this), DateRangeOrderHistoryView__uget_VIEWALLORDERS(this)) == 0))) {
					l_rangeDate = jm_toString_0(Long__new_1(l_currentTime))
					if (jexc != 0) {
						break
					}
				}
				var l_rangeDateLong int64 = jm_longValue_0(Long__new_1(l_rangeDate))
				_ = l_rangeDateLong
				if (jexc != 0) {
					break
				}
				DateRangeOrderHistoryView__uset_fromDate(this, jm_toString_0(Long__new_1(jlsub(l_currentTime, l_rangeDateLong))))
				if (jexc != 0) {
					break
				}
				var l_time int64 = jr_newString1(jm_toString_0(Long__new_1(l_currentTime)))
				_ = l_time
				if (jexc != 0) {
					break
				}
				DateRangeOrderHistoryView__uset_toDate(this, l_time)
			} else if jt(jb((jm_compareTo_1__hS(DateRangeOrderHistoryView__uget_dateType(this), OrderHistoryData__sget_TYPECAESAR()) == 0))) {
				var l_calendar int64 = Calendar__s_getInstance_0()
				_ = l_calendar
				if (jexc != 0) {
					break
				}
				jm_setCalendar_5__hOSSSS(TimeUtil__s_getInstance_0(), l_calendar, DateRangeOrderHistoryView__uget_fromYear(this), DateRangeOrderHistoryView__uget_fromMonth(this), DateRangeOrderHistoryView__uget_fromDay(this), DateRangeOrderHistoryView__uget_fromHour(this))
				if (jexc != 0) {
					break
				}
				DateRangeOrderHistoryView__uset_fromDate(this, jm_toString_0(Long__new_1(jm_getTimeInMillis_0(l_calendar))))
				if (jexc != 0) {
					break
				}
				jm_setCalendar_5__hOSSSS(TimeUtil__s_getInstance_0(), l_calendar, DateRangeOrderHistoryView__uget_toYear(this), DateRangeOrderHistoryView__uget_toMonth(this), DateRangeOrderHistoryView__uget_toDay(this), DateRangeOrderHistoryView__uget_toHour(this))
				if (jexc != 0) {
					break
				}
				DateRangeOrderHistoryView__uset_toDate(this, jm_toString_0(Long__new_1(jm_getTimeInMillis_0(l_calendar))))
				if (jexc != 0) {
					break
				}
			}
			if jt(jb((jt(jm_isEmpty_1__hS(StringValidationUtil__s_getInstance_0(), DateRangeOrderHistoryView__uget_toDate(this))) || jt(jb((jm_length_0(DateRangeOrderHistoryView__uget_toDate(this)) > DateRangeOrderHistoryView__uget_MAXLEN(this))))))) {
				l_isValid = 0
			}
			if jt(jb((jt(jm_isEmpty_1__hS(StringValidationUtil__s_getInstance_0(), DateRangeOrderHistoryView__uget_fromDate(this))) || jt(jb((jm_length_0(DateRangeOrderHistoryView__uget_fromDate(this)) > DateRangeOrderHistoryView__uget_MAXLEN(this))))))) {
				l_isValid = 0
			}
		}
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			var l_stringBuffer int64 = StringMaker__new_0()
			_ = l_stringBuffer
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_7ace6ba66eb2, "Attempt to View orders in (fromDate="))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, DateRangeOrderHistoryView__uget_fromDate(this))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_bd603cb7a021, ",toDate="))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, DateRangeOrderHistoryView__uget_toDate(this))
			if (jexc != 0) {
				break
			}
			jm_append_1__hS(l_stringBuffer, jr_literal(&jls_ba7404b76eea, ")"))
			if (jexc != 0) {
				break
			}
			jm_putF_3__hSOS(DateRangeOrderHistoryView__uget_logUtil(this), jm_toString_0(l_stringBuffer), this, jgetf_IS_VALID(DateRangeOrderHistoryView__uget_commonStrings(this)))
			if (jexc != 0) {
				break
			}
		}
		return l_isValid
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEW(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(DateRangeOrderHistoryView__uget_logUtil(this), jr_literal(&jls_595001ed5a28, "Exception in validation"), this, jgetf_IS_VALID(DateRangeOrderHistoryView__uget_commonStrings(this)), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return 0
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DateRangeOrderHistoryView__m_toValidationInfoDoc_0(this int64) int64 {
	return 0
	return 0
	return 0
}
func DateRangeOrderHistoryView__m_toValidationInfoNode_1__pO(this int64, p_document int64) int64 {
	var l_document int64 = p_document
	_ = l_document
	return 0
	return 0
	return 0
}
func DateRangeOrderHistoryView__m_validationInfo_0(this int64) int64 {
	for {
		var l_result int64 = StringMaker__new_0()
		_ = l_result
		if (jexc != 0) {
			break
		}
		if jt(jb((jt(jb((DateRangeOrderHistoryView__uget_dateType(this) == 0))) || jt((jb((jt(jb((jm_compareTo_1__hS(DateRangeOrderHistoryView__uget_dateType(this), OrderHistoryData__sget_TYPELONG()) != 0))) && jt(jb((jm_compareTo_1__hS(DateRangeOrderHistoryView__uget_dateType(this), OrderHistoryData__sget_TYPECAESAR()) != 0)))))))))) {
			jm_append_1__hS(l_result, jr_literal(&jls_ebf4586ff93a, "DATETYPE not recognized"))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jt(jm_isEmpty_1__hS(StringValidationUtil__s_getInstance_0(), DateRangeOrderHistoryView__uget_toDate(this))) || jt(jb((jm_length_0(DateRangeOrderHistoryView__uget_toDate(this)) > DateRangeOrderHistoryView__uget_MAXLEN(this))))))) {
			jm_append_1__hS(l_result, jr_literal(&jls_38fbd6b07af9, "Invalid To Date"))
			if (jexc != 0) {
				break
			}
		}
		if jt(jb((jt(jm_isEmpty_1__hS(StringValidationUtil__s_getInstance_0(), DateRangeOrderHistoryView__uget_fromDate(this))) || jt(jb((jm_length_0(DateRangeOrderHistoryView__uget_fromDate(this)) > DateRangeOrderHistoryView__uget_MAXLEN(this))))))) {
			jm_append_1__hS(l_result, jr_literal(&jls_581eb90f030e, "Invalid From Date"))
			if (jexc != 0) {
				break
			}
		}
		return jm_toString_0(l_result)
		break
	}
	if ((jexc != 0) && (jr_catch(jcid_Exception))) {
		var l_e int64 = jexc
		_ = l_e
		jexc = 0
		if jt(jm_contains_1__hU(LogConfigTypes__sget_LOGGING(), jgetf_VIEWERROR(LogConfigTypeFactory__s_getInstance_0()))) {
			jm_put_4__hSOSU(DateRangeOrderHistoryView__uget_logUtil(this), jr_literal(&jls_326bcf2ce63a, "Failed to generate validation error info"), this, jr_literal(&jls_e90de8618f5a, "validationInfo()"), l_e)
			if (jexc != 0) {
				return 0
			}
		}
		return jr_literal(&jls_cdc5e5a235ba, "Error Getting Validation Info")
	}
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func DateRangeOrderHistoryView__m_getTransformInfoInterface_0(this int64) int64 {
	return HttpStoreComponentView__m_getTransformInfoInterface_0(this)
	return 0
	return 0
}
var jls_926c22f53407 int64 = 0
var jls_91566da6f902 int64 = 0
var jls_e528626175ac int64 = 0
var jls_c912857a3b24 int64 = 0
var jls_5592f8e4c5a0 int64 = 0
var jls_2474562e354c int64 = 0
var jls_31561f353a43 int64 = 0
var jls_7ace6ba66eb2 int64 = 0
var jls_bd603cb7a021 int64 = 0
var jls_d80fdc9fd465 int64 = 0
var jls_083325d7625d int64 = 0
var jls_8cc867d01e4d int64 = 0
var jls_8cdc0846775d int64 = 0
var jls_d19c8109942b int64 = 0
var jls_ba46cadd7ad4 int64 = 0
var jls_13baa511088c int64 = 0
var jls_039f215b747e int64 = 0
var jls_a32cde6fee50 int64 = 0
var jls_ba7404b76eea int64 = 0
var jls_595001ed5a28 int64 = 0
var jls_ebf4586ff93a int64 = 0
var jls_38fbd6b07af9 int64 = 0
var jls_581eb90f030e int64 = 0
var jls_326bcf2ce63a int64 = 0
var jls_e90de8618f5a int64 = 0
var jls_cdc5e5a235ba int64 = 0


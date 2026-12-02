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
// jpackage org.allbinary.logic.visual.transform.info
// jclass BasicViewData extends Object
// jfield BasicViewData GENERICDIR USERDIR ADDRESSDIR BILLINGADDRESSDIR SHIPPINGADDRESSDIR COMMERCEDIR INVENTORYDIR BASKETDIR ITEMDIR MONEYDIR SHIPPINGDIR ORDERDIR ORDEREMAILDIR ORDERHISTORYDIR ORDERREVIEWDIR PAYMENTDIR GENERATIONDIR PRODUCTSDIR IGNOREXMLXSL REVIEWORDERVIEWXSL ORDERVIEWXSL INVENTORYXSL BASKETXSL CHECKOUTBASKETXSL MINIBASKETXSL BILLINGADDRESSCHANGEFORMXSL BILLINGADDRESSINPUTFORMXSL BILLINGADDRESSVIEWXSL SHIPPINGADDRESSCHANGEFORMXSL SHIPPINGADDRESSINPUTFORMXSL SHIPPINGADDRESSVIEWXSL NEWTAXADDRESSXSL EDITTAXADDRESSXSL SHIPPINGMETHODSXSL ORDERCUSTOMEREMAILVIEWXSL ORDERMANAGEREMAILVIEWXSL EDITCUSTOMERXSL ORDERHISTORYXSL PAYMENTVIEWXSL SUMMARYXSL PAYMENTGATEWAYOPTIONSXSL MAKEPAYMENTVIEWXSL
var BasicViewData__sinit int64 = 0
var BasicViewData__sv_instance int64 = 0
func BasicViewData__sget_instance() int64 {
	BasicViewData__clinit()
	return BasicViewData__sv_instance
	return 0
}
func BasicViewData__sset_instance(v int64) int64 {
	BasicViewData__clinit()
	BasicViewData__sv_instance = v
	return v
	return 0
}
func BasicViewData__clinit() int64 {
	if (BasicViewData__sinit != 0) {
		return 0
	}
	BasicViewData__sinit = 1
	Object__clinit()
	BasicViewData__sv_instance = BasicViewData__new_0()
	return 0
	return 0
}
func BasicViewData__initFields(this int64) int64 {
	BasicViewData__uset_GENERICDIR(this, jr_literal(&jls_1d041a0effc0, "generic/"))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_USERDIR(this, jr_concat(BasicViewData__uget_GENERICDIR(this), jr_literal(&jls_a9ddff8fdc81, "user/")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_ADDRESSDIR(this, jr_concat(BasicViewData__uget_USERDIR(this), jr_literal(&jls_3e68042cca77, "address/")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_BILLINGADDRESSDIR(this, jr_concat(BasicViewData__uget_ADDRESSDIR(this), jr_literal(&jls_b57e1c749ba9, "billing/")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_SHIPPINGADDRESSDIR(this, jr_concat(BasicViewData__uget_ADDRESSDIR(this), jr_literal(&jls_cd1f3807ed88, "shipping/")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_COMMERCEDIR(this, jr_concat(BasicViewData__uget_USERDIR(this), jr_literal(&jls_7492c8fd9859, "commerce/")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_INVENTORYDIR(this, jr_concat(BasicViewData__uget_COMMERCEDIR(this), jr_literal(&jls_ae6ff11fbada, "inventory/")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_BASKETDIR(this, jr_concat(BasicViewData__uget_INVENTORYDIR(this), jr_literal(&jls_7e658f0e4e1b, "basket/")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_ITEMDIR(this, jr_concat(BasicViewData__uget_INVENTORYDIR(this), jr_literal(&jls_89381c7dfc36, "item/")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_MONEYDIR(this, jr_concat(BasicViewData__uget_COMMERCEDIR(this), jr_literal(&jls_9eebcaea5df4, "money/")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_SHIPPINGDIR(this, jr_concat(BasicViewData__uget_COMMERCEDIR(this), jr_literal(&jls_cd1f3807ed88, "shipping/")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_ORDERDIR(this, jr_concat(BasicViewData__uget_INVENTORYDIR(this), jr_literal(&jls_dc4334fee0c9, "order/")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_ORDEREMAILDIR(this, jr_concat(BasicViewData__uget_ORDERDIR(this), jr_literal(&jls_d92db358eae9, "email/")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_ORDERHISTORYDIR(this, jr_concat(BasicViewData__uget_ORDERDIR(this), jr_literal(&jls_2ba40be6d05b, "history/")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_ORDERREVIEWDIR(this, jr_concat(BasicViewData__uget_ORDERDIR(this), jr_literal(&jls_bd67bae6b6cc, "review/")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_PAYMENTDIR(this, jr_concat(BasicViewData__uget_MONEYDIR(this), jr_literal(&jls_611c4587227f, "payment/")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_GENERATIONDIR(this, jr_concat(BasicViewData__uget_GENERICDIR(this), jr_literal(&jls_3fe72762f605, "generation/")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_PRODUCTSDIR(this, jr_concat(BasicViewData__uget_GENERICDIR(this), jr_literal(&jls_5df8bd1d7e5a, "products/")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_IGNOREXMLXSL(this, jr_concat(BasicViewData__uget_GENERICDIR(this), jr_literal(&jls_5d26662cc022, "ignoreXmlView.xsl")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_REVIEWORDERVIEWXSL(this, jr_concat(BasicViewData__uget_ORDERREVIEWDIR(this), jr_literal(&jls_1a1fa3f1236b, "reviewOrderView.xsl")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_ORDERVIEWXSL(this, BasicViewData__uget_REVIEWORDERVIEWXSL(this))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_INVENTORYXSL(this, jr_concat(BasicViewData__uget_INVENTORYDIR(this), jr_literal(&jls_f955f23e7c6a, "inventory.xsl")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_BASKETXSL(this, jr_concat(BasicViewData__uget_BASKETDIR(this), jr_literal(&jls_9a227ef362f5, "basket.xsl")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_CHECKOUTBASKETXSL(this, jr_concat(BasicViewData__uget_BASKETDIR(this), jr_literal(&jls_23585e4d9fd4, "staticBasket.xsl")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_MINIBASKETXSL(this, jr_concat(BasicViewData__uget_BASKETDIR(this), jr_literal(&jls_4682d420720a, "miniBasket.xsl")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_BILLINGADDRESSCHANGEFORMXSL(this, jr_concat(BasicViewData__uget_BILLINGADDRESSDIR(this), jr_literal(&jls_ef86421d2f26, "billingAddressChangeForm.xsl")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_BILLINGADDRESSINPUTFORMXSL(this, jr_concat(BasicViewData__uget_BILLINGADDRESSDIR(this), jr_literal(&jls_bd5f7a6a4d49, "billingAddressInputForm.xsl")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_BILLINGADDRESSVIEWXSL(this, jr_concat(BasicViewData__uget_BILLINGADDRESSDIR(this), jr_literal(&jls_5d3b31beca70, "billingAddressView.xsl")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_SHIPPINGADDRESSCHANGEFORMXSL(this, jr_concat(BasicViewData__uget_SHIPPINGADDRESSDIR(this), jr_literal(&jls_568327382e9f, "shippingAddressChangeForm.xsl")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_SHIPPINGADDRESSINPUTFORMXSL(this, jr_concat(BasicViewData__uget_SHIPPINGADDRESSDIR(this), jr_literal(&jls_3460906808d2, "shippingAddressInputForm.xsl")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_SHIPPINGADDRESSVIEWXSL(this, jr_concat(BasicViewData__uget_SHIPPINGADDRESSDIR(this), jr_literal(&jls_8beee556a34c, "shippingAddressView.xsl")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_NEWTAXADDRESSXSL(this, jr_concat(BasicViewData__uget_SHIPPINGADDRESSDIR(this), jr_literal(&jls_75b34a79ccac, "newTaxAddressView.xsl")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_EDITTAXADDRESSXSL(this, jr_concat(BasicViewData__uget_SHIPPINGADDRESSDIR(this), jr_literal(&jls_009f7c60b454, "editTaxAddressView.xsl")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_SHIPPINGMETHODSXSL(this, jr_concat(BasicViewData__uget_SHIPPINGDIR(this), jr_literal(&jls_796013fb2538, "shippingMethods.xsl")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_ORDERCUSTOMEREMAILVIEWXSL(this, jr_concat(BasicViewData__uget_ORDEREMAILDIR(this), jr_literal(&jls_20c474f389f0, "orderCustomerEmailView.xsl")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_ORDERMANAGEREMAILVIEWXSL(this, jr_concat(BasicViewData__uget_ORDEREMAILDIR(this), jr_literal(&jls_494dd9a2c110, "orderManagerEmailView.xsl")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_EDITCUSTOMERXSL(this, jr_concat(BasicViewData__uget_USERDIR(this), jr_literal(&jls_0dc82c7614ee, "editCustomerInputForm.xsl")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_ORDERHISTORYXSL(this, jr_concat(BasicViewData__uget_ORDERHISTORYDIR(this), jr_literal(&jls_701abb468690, "orderHistory.xsl")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_PAYMENTVIEWXSL(this, jr_concat(BasicViewData__uget_PAYMENTDIR(this), jr_literal(&jls_f79499a6a1b0, "paymentView.xsl")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_SUMMARYXSL(this, jr_concat(BasicViewData__uget_ITEMDIR(this), jr_literal(&jls_2c56d3718156, "summary/summary.xsl")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_PAYMENTGATEWAYOPTIONSXSL(this, jr_concat(BasicViewData__uget_PAYMENTDIR(this), jr_literal(&jls_2ce6454be212, "paymentGatewayOptions.xsl")))
	if (jexc != 0) {
		return 0
	}
	BasicViewData__uset_MAKEPAYMENTVIEWXSL(this, jr_concat(jr_concat(BasicViewData__uget_PAYMENTDIR(this), jr_literal(&jls_363e85075d95, "invoice/")), jr_literal(&jls_39df39b2e08a, "makePayment.xsl")))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func BasicViewData__s_getInstance_0() int64 {
	BasicViewData__clinit()
	return BasicViewData__sget_instance()
	return 0
	return 0
}
func BasicViewData__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	BasicViewData__initFields(this)
	return 0
	return 0
}
func BasicViewData__new_0() int64 {
	BasicViewData__clinit()
	var this int64 = jnew(jcid_BasicViewData, jsize_BasicViewData)
	_ = this
	BasicViewData__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
var jls_1d041a0effc0 int64 = 0
var jls_a9ddff8fdc81 int64 = 0
var jls_3e68042cca77 int64 = 0
var jls_b57e1c749ba9 int64 = 0
var jls_cd1f3807ed88 int64 = 0
var jls_7492c8fd9859 int64 = 0
var jls_ae6ff11fbada int64 = 0
var jls_7e658f0e4e1b int64 = 0
var jls_89381c7dfc36 int64 = 0
var jls_9eebcaea5df4 int64 = 0
var jls_dc4334fee0c9 int64 = 0
var jls_d92db358eae9 int64 = 0
var jls_2ba40be6d05b int64 = 0
var jls_bd67bae6b6cc int64 = 0
var jls_611c4587227f int64 = 0
var jls_3fe72762f605 int64 = 0
var jls_5df8bd1d7e5a int64 = 0
var jls_5d26662cc022 int64 = 0
var jls_1a1fa3f1236b int64 = 0
var jls_f955f23e7c6a int64 = 0
var jls_9a227ef362f5 int64 = 0
var jls_23585e4d9fd4 int64 = 0
var jls_4682d420720a int64 = 0
var jls_ef86421d2f26 int64 = 0
var jls_bd5f7a6a4d49 int64 = 0
var jls_5d3b31beca70 int64 = 0
var jls_568327382e9f int64 = 0
var jls_3460906808d2 int64 = 0
var jls_8beee556a34c int64 = 0
var jls_75b34a79ccac int64 = 0
var jls_009f7c60b454 int64 = 0
var jls_796013fb2538 int64 = 0
var jls_20c474f389f0 int64 = 0
var jls_494dd9a2c110 int64 = 0
var jls_0dc82c7614ee int64 = 0
var jls_701abb468690 int64 = 0
var jls_f79499a6a1b0 int64 = 0
var jls_2c56d3718156 int64 = 0
var jls_2ce6454be212 int64 = 0
var jls_363e85075d95 int64 = 0
var jls_39df39b2e08a int64 = 0


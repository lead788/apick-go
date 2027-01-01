# 호출 목록 / Service list

자동 생성 파일입니다(`scripts/generate_go.js`). 요청 값 이름과 응답은 [에이픽 개발가이드](https://apick.app/dev_guide)를 보세요.
Generated file. See the [APICK developer guide](https://apick.app/dev_guide) for parameters and responses.

| Go 메서드 / method | 방식 / HTTP | 경로 / path | 출력 / output |
| --- | --- | --- | --- |
| `BusinessDetails` | POST | `/rest/biz_detail` | JSON |
| `VentureBusiness` | POST | `/rest/venture_biz_info` | JSON |
| `EcommerceRegistration` | POST | `/rest/ecommerce_registration` | JSON |
| `TrackParcel` | POST | `/rest/parcel_tracking` | JSON |
| `TrackParcelAuto` | POST | `/rest/parcel_tracking_auto` | JSON |
| `ValidateEmail` | POST | `/rest/check_email_valid` | JSON |
| `ValidatePhone` | POST | `/rest/check_phone_valid` | JSON |
| `Holidays` | POST | `/rest/holiday_info` | JSON |
| `SearchAddress` | POST | `/rest/search_juso` | JSON |
| `VehicleModelInfo` | POST | `/rest/vehicle_model_info` | JSON |
| `VehicleCatalog` | POST | `/rest/vehicle_catalog` | JSON |
| `Ocr` | POST | `/rest/ocr` | JSON |
| `ReadBusinessDocument` | POST | `/rest/business_doc_ocr` | JSON |
| `FaceSimilarity` | POST | `/rest/face_similarity` | JSON |
| `MaskResidentNumber` | POST | `/rest/hide_rrn` | 파일 / file |
| `MaskResidenceCard` | POST | `/rest/identity_document_residence_card` | JSON |
| `MaskPassport` | POST | `/rest/identity_document_passport` | JSON |
| `MaskIdCard` | POST | `/rest/identity_document_id_card` | JSON |
| `MaskDriverLicense` | POST | `/rest/identity_document_driver_license` | JSON |
| `DnsLookup` | POST | `/rest/nslookup` | JSON |
| `Geolocate` | POST | `/rest/location` | JSON |
| `Whois` | POST | `/rest/whois` | JSON |
| `GoogleSearch` | POST | `/rest/google_search` | JSON |
| `GoogleImageSearch` | POST | `/rest/google_image_search` | JSON |
| `GoogleNewsSearch` | POST | `/rest/google_news_search` | JSON |
| `GoogleShoppingSearch` | POST | `/rest/google_shopping_search` | JSON |
| `GoogleMapsSearch` | POST | `/rest/google_maps_search` | JSON |
| `GoogleRankCheck` | POST | `/rest/google_rank_check` | JSON |
| `InstagramProfile` | POST | `/rest/instagram_profile` | JSON |
| `InstagramPost` | POST | `/rest/instagram_post` | JSON |
| `TiktokProfile` | POST | `/rest/tiktok_profile` | JSON |
| `AmazonProduct` | POST | `/rest/amazon_product` | JSON |
| `XProfile` | POST | `/rest/x_profile` | JSON |
| `XPost` | POST | `/rest/x_post` | JSON |
| `CoupangProduct` | POST | `/rest/coupang_product` | JSON |
| `NaverShoppingProduct` | POST | `/rest/naver_shopping_product` | JSON |
| `LinkedinProfile` | POST | `/rest/linkedin_profile` | JSON |
| `LinkedinCompany` | POST | `/rest/linkedin_company` | JSON |
| `LinkedinJob` | POST | `/rest/linkedin_job` | JSON |
| `CourtAuction` | POST | `/rest/court_auction` | JSON |
| `CourtAuctionSearch` | POST | `/rest/court_auction_search` | JSON |
| `CourtAuctionChanges` | POST | `/rest/court_auction_changes` | JSON |
| `CourtAuctionPhotos` | POST | `/rest/court_auction_photos` | JSON |
| `CourtAuctionDocs` | POST | `/rest/court_auction_docs` | JSON |
| `CourtAuctionDocsStatus` | POST | `/rest/court_auction_docs/status` | JSON |
| `CourtAuctionAppraisal` | POST | `/rest/court_auction_appraisal` | JSON |
| `CourtAuctionAppraisalStatus` | POST | `/rest/court_auction_appraisal/status` | JSON |
| `CourtAuctionJob` | GET | `/rest/court_auction_jobs/{jobId}` | JSON |
| `CourtAuctionJobFile` | GET | `/rest/court_auction_jobs/{jobId}/file` | 파일 / file |
| `BidNotice` | POST | `/rest/bid_notice` | JSON |
| `BidAward` | POST | `/rest/bid_award` | JSON |
| `DartDisclosure` | POST | `/rest/dart_disclosure` | JSON |
| `DartCompany` | POST | `/rest/dart_company` | JSON |
| `DartFinancials` | POST | `/rest/dart_financials` | JSON |
| `RtmsTrade` | POST | `/rest/rtms_trade` | JSON |
| `RtmsRent` | POST | `/rest/rtms_rent` | JSON |
| `RegistryDocVerify` | POST | `/rest/registry_doc_verify` | JSON |
| `RegistryPdfParse` | POST | `/rest/registry_pdf_parse` | JSON |
| `CorpFinance` | POST | `/rest/corp_finance` | JSON |
| `BuildingRegister` | POST | `/rest/bldrgst` | JSON |
| `AppReviews` | POST | `/rest/app_reviews` | JSON |
| `VehicleEmission` | POST | `/rest/vehicle_emission` | JSON |
| `ExchangeRate` | POST | `/rest/exchange_rate` | JSON |
| `VehicleRecall` | POST | `/rest/vehicle_recall` | JSON |
| `HipassUnpaid` | POST | `/rest/hipass_unpaid` | JSON |
| `BuildingUseCheck` | POST | `/rest/building_use_check` | JSON |
| `RegistryOwnerMatch` | POST | `/rest/registry_owner_match` | JSON |
| `RegistrySecuredRights` | POST | `/rest/registry_secured_rights` | JSON |
| `RegistryRestrictions` | POST | `/rest/registry_restrictions` | JSON |
| `JeonseRegistryCheck` | POST | `/rest/pkg_jeonse_registry_check` | JSON |
| `DebarredCheck` | POST | `/rest/debarred_check` | JSON |
| `VehicleFloodCheck` | POST | `/rest/vehicle_flood_check` | JSON |
| `VehicleRecallCheck` | POST | `/rest/vehicle_recall_check` | JSON |
| `UsedCarCheck` | POST | `/rest/pkg_used_car_check` | JSON |
| `RegistryTrustCheck` | POST | `/rest/registry_trust_check` | JSON |
| `RegistrySharedOwnership` | POST | `/rest/registry_shared_ownership` | JSON |
| `BuildingAgeCheck` | POST | `/rest/building_age_check` | JSON |
| `BizActiveCheck` | POST | `/rest/biz_active_check` | JSON |
| `BizCeoMatch` | POST | `/rest/biz_ceo_match` | JSON |
| `PartnerOnboardingCheck` | POST | `/rest/pkg_partner_onboarding` | JSON |
| `SaleRegistryCheck` | POST | `/rest/pkg_sale_registry_check` | JSON |
| `VehicleTaxCalc` | POST | `/rest/vehicle_tax_calc` | JSON |
| `GeoStandardize` | POST (JSON) | `/rest/geo_standardize` | JSON |
| `GeoBatchGeocode` | POST (JSON) | `/rest/geo_batch_geocode` | JSON |
| `GeoReverse` | POST (JSON) | `/rest/geo_reverse` | JSON |
| `GeoAddressSearch` | POST (JSON) | `/rest/geo_address_search` | JSON |
| `GeoPlaceSearch` | POST (JSON) | `/rest/geo_place_search` | JSON |
| `GeoAdminCode` | POST (JSON) | `/rest/geo_admin_code` | JSON |
| `GeoCompareAddress` | POST (JSON) | `/rest/geo_compare_address` | JSON |
| `GeoMeasure` | POST (JSON) | `/rest/geo_measure` | JSON |
| `GeoGeojsonAnalyze` | POST (JSON) | `/rest/geo_geojson_analyze` | JSON |
| `GeoAddressQuality` | POST (JSON) | `/rest/geo_address_quality` | JSON |
| `GeoAddressAutocomplete` | POST (JSON) | `/rest/geo_address_autocomplete` | JSON |
| `GeoDistrictBoundary` | POST (JSON) | `/rest/geo_district_boundary` | JSON |
| `GeoNeighborhood` | POST (JSON) | `/rest/geo_neighborhood` | JSON |
| `RegistryRealestateSearch` | POST | `/rest/registry_realestate_search` | JSON |
| `RegistryCorporateSearch` | POST | `/rest/registry_corporate_search` | JSON |
| `CreateRegistryRealestateJob` | POST | `/rest/registry_realestate_jobs` | 파일 / file |
| `CreateRegistryCorporateJob` | POST | `/rest/registry_corporate_jobs` | 파일 / file |
| `Screenshot` | POST | `/rest/url_screenshot` | 파일 / file |
| `YoutubeMetadata` | POST | `/rest/youtube_metadata` | JSON |
| `YoutubeThumbnail` | POST | `/rest/youtube_thumbnail` | 파일 / file |
| `YoutubeSubtitleList` | POST | `/rest/youtube_subtitle_list` | JSON |
| `YoutubeSubtitle` | POST | `/rest/youtube_subtitle` | 파일 / file |
| `YoutubeSearch` | POST | `/rest/youtube_search` | JSON |
| `YoutubeChannel` | POST | `/rest/youtube_channel` | JSON |
| `YoutubePlaylist` | POST | `/rest/youtube_playlist` | JSON |
| `YoutubeHashtag` | POST | `/rest/youtube_hashtag` | JSON |
| `YoutubeComments` | POST | `/rest/youtube_comments` | JSON |
| `CreateTtsJob` | POST | `/rest/tts/jobs` | JSON |
| `CreateVideoJob` | POST | `/rest/seedance/jobs` | JSON |
| `HtmlToPdf` | POST | `/rest/html_to_pdf` | 파일 / file |
| `DocumentCreate` | POST (JSON) | `/rest/document_create` | JSON |
| `DocumentList` | POST (JSON) | `/rest/document_list` | JSON |
| `DocumentGet` | POST (JSON) | `/rest/document_get` | JSON |
| `DocumentUpdate` | POST (JSON) | `/rest/document_update` | JSON |
| `DocumentDelete` | POST (JSON) | `/rest/document_delete` | JSON |
| `DocumentAiWrite` | POST (JSON) | `/rest/document_ai_write` | JSON |
| `DocumentQuote` | POST (JSON) | `/rest/document_quote` | JSON |
| `DocumentDownload` | POST (JSON) | `/rest/document_download` | 파일 / file |
| `DocumentQuota` | POST (JSON) | `/rest/document_quota` | JSON |
| `DocumentTemplate` | POST (JSON) | `/rest/document_template` | JSON |
| `DocumentTemplates` | POST (JSON) | `/rest/document_templates` | JSON |
| `DocumentAssist` | POST (JSON) | `/rest/document_assist` | JSON |
| `DocumentReview` | POST (JSON) | `/rest/document_review` | JSON |
| `DocumentAttachmentList` | POST (JSON) | `/rest/document_attachment_list` | JSON |
| `DocumentAttachmentAdd` | POST (JSON) | `/rest/document_attachment_add` | JSON |
| `DocumentAttachmentRemove` | POST (JSON) | `/rest/document_attachment_remove` | JSON |
| `DocumentDownloadBundle` | POST (JSON) | `/rest/document_download_bundle` | 파일 / file |
| `DocumentDownloadPdf` | POST (JSON) | `/rest/document_download_pdf` | 파일 / file |
| `DocumentWorkflowQuote` | POST (JSON) | `/rest/document_workflow_quote` | JSON |
| `DocumentWorkflowStart` | POST (JSON) | `/rest/document_workflow_start` | JSON |
| `DocumentWorkflowGet` | POST (JSON) | `/rest/document_workflow_get` | JSON |
| `DocumentWorkflowAnswer` | POST (JSON) | `/rest/document_workflow_answer` | JSON |
| `DocumentWorkflowApply` | POST (JSON) | `/rest/document_workflow_apply` | JSON |
| `DocumentWorkflowCancel` | POST (JSON) | `/rest/document_workflow_cancel` | JSON |
| `DocumentVerify` | POST (JSON) | `/rest/document_verify` | JSON |
| `DocumentFinalize` | POST (JSON) | `/rest/document_finalize` | JSON |
| `FormDocument` | POST (JSON) | `/rest/form_document` | 파일 / file |
| `FormBundle` | POST | `/rest/form_document_batch` | 파일 / file |
| `FormList` | POST | `/rest/form_list` | JSON |
| `FormFields` | POST | `/rest/form_fields` | JSON |
| `FormPreview` | POST | `/rest/form_preview` | JSON |
| `FormAiFill` | POST (JSON) | `/rest/form_ai_fill` | JSON |
| `JsonToExcel` | POST | `/rest/json_to_excel` | 파일 / file |
| `Summarize` | POST | `/rest/llm/text_summary` | JSON |
| `Polish` | POST | `/rest/llm/text_polish` | JSON |
| `GenerateImages` | POST | `/rest/image-generation/generate` | JSON |
| `RequestEmployment` | POST | `/rest/req_employment` | JSON |
| `RequestPersonalIncome` | POST | `/rest/req_personal_income` | JSON |
| `RequestNpsJoinHistory` | POST | `/rest/req_nps_join_history` | JSON |
| `RequestNpsDeductionCert` | POST | `/rest/req_nps_deduction_cert` | JSON |
| `RequestNpsCareerHistory` | POST | `/rest/req_nps_career_history` | JSON |
| `RequestNpsJoinCert` | POST | `/rest/req_nps_join_cert` | JSON |
| `RequestNpsCareerCert` | POST | `/rest/req_nps_career_cert` | JSON |
| `RequestNpsLumpSumCert` | POST | `/rest/req_nps_lump_sum_cert` | JSON |
| `RequestNpsRehabilitationCert` | POST | `/rest/req_nps_rehabilitation_cert` | JSON |
| `RequestNpsPensionTaxCert` | POST | `/rest/req_nps_pension_tax_cert` | JSON |
| `RequestNpsPensionPaymentCert` | POST | `/rest/req_nps_pension_payment_cert` | JSON |
| `RequestNpsMemberCert` | POST | `/rest/req_nps_member_cert` | JSON |
| `RequestNpsPaidCert` | POST | `/rest/req_nps_paid_cert` | JSON |
| `RequestNpsContributionUnpaidCert` | POST | `/rest/req_nps_contribution_unpaid_cert` | JSON |
| `RequestDrivingLicense` | POST | `/rest/req_driving_license` | JSON |
| `RequestDrivingLicenseValid` | POST | `/rest/req_driving_license_valid` | JSON |
| `RequestHealthCheckup` | POST | `/rest/req_health_checkup` | JSON |
| `RequestCashReceiptDeduction` | POST | `/rest/req_cash_receipt_deduction` | JSON |
| `RequestTaxReturnHistory` | POST | `/rest/req_tax_return_history` | JSON |
| `RequestIncomeAmountCert` | POST | `/rest/req_income_amount_cert` | JSON |
| `RequestPensionCreditCert` | POST | `/rest/req_pension_credit_cert` | JSON |
| `RequestFactCert` | POST | `/rest/req_fact_cert` | JSON |
| `RequestTaxClearanceCert` | POST | `/rest/req_tax_clearance_cert` | JSON |
| `RequestIncomeCertBundle` | POST | `/rest/req_income_cert_bundle` | JSON |
| `RequestBusinessCertBundle` | POST | `/rest/req_business_cert_bundle` | JSON |
| `RequestBusinessRegistrationCert` | POST | `/rest/req_business_registration_cert` | JSON |
| `RequestVatTaxBaseCert` | POST | `/rest/req_vat_tax_base_cert` | JSON |
| `RequestFinancialStatementCert` | POST | `/rest/req_financial_statement_cert` | JSON |
| `RequestClosureCert` | POST | `/rest/req_closure_cert` | JSON |
| `RequestResidentRegistration` | POST | `/rest/req_resident_registration` | JSON |
| `RequestResidentRegistrationCho` | POST | `/rest/req_resident_registration_cho` | JSON |
| `RequestGov24Bundle` | POST | `/rest/req_gov24_bundle` | JSON |
| `RequestVehicleRegisterDoc` | POST | `/rest/req_vehicle_register_doc` | JSON |
| `RequestNpsBundle` | POST | `/rest/req_nps_bundle` | JSON |
| `RequestHometaxBundle` | POST | `/rest/req_hometax_bundle` | JSON |
| `RequestHometaxBizBundle` | POST | `/rest/req_hometax_biz_bundle` | JSON |
| `RequestEfineLicenseInfo` | POST | `/rest/req_efine_license_info` | JSON |
| `RequestEfinePenaltyPoints` | POST | `/rest/req_efine_penalty_points` | JSON |
| `RequestEfineLicenseSuspension` | POST | `/rest/req_efine_license_suspension` | JSON |
| `RequestEfineLicenseIncapacity` | POST | `/rest/req_efine_license_incapacity` | JSON |
| `RequestEfineInternationalLicense` | POST | `/rest/req_efine_international_license` | JSON |
| `RequestEfineMuinList` | POST | `/rest/req_efine_muin_list` | JSON |
| `RequestEfineFineUnpaid` | POST | `/rest/req_efine_fine_unpaid` | JSON |
| `RequestEfineFinePaid` | POST | `/rest/req_efine_fine_paid` | JSON |
| `RequestEfinePenaltyUnpaid` | POST | `/rest/req_efine_penalty_unpaid` | JSON |
| `RequestEfinePenaltyPaid` | POST | `/rest/req_efine_penalty_paid` | JSON |
| `RequestEfineViolationCheck` | POST | `/rest/req_efine_violation_check` | JSON |
| `RequestEfineAccidentConfirm` | POST | `/rest/req_efine_accident_confirm` | JSON |
| `RequestEfineBundle` | POST | `/rest/req_efine_bundle` | JSON |
| `RequestEmploymentInsuranceBurden` | POST | `/rest/req_employment_insurance_burden` | JSON |
| `RequestGwangjuWaterBill` | POST | `/rest/req_gwangju_water_bill` | JSON |
| `RequestTechCertVerify` | POST | `/rest/req_tech_cert_verify` | JSON |
| `RequestSocialInsuranceWorkplace` | POST | `/rest/req_social_insurance_workplace` | JSON |
| `RequestNhisPremiumStatus` | POST | `/rest/req_nhis_premium_status` | JSON |
| `RequestAccidentFree7y` | POST | `/rest/req_accident_free_7y` | JSON |
| `RequestFranchiseSalesTotal` | POST | `/rest/req_franchise_sales_total` | JSON |
| `RequestBizPurchaseTotal` | POST | `/rest/req_biz_purchase_total` | JSON |
| `RequestConsumerUsageTotal` | POST | `/rest/req_consumer_usage_total` | JSON |
| `RequestStandardPayHistory` | POST | `/rest/req_standard_pay_history` | JSON |
| `RequestPassportStatus` | POST | `/rest/req_passport_status` | JSON |
| `RequestPassportHistory` | POST | `/rest/req_passport_history` | JSON |
| `WebScrape` | POST (JSON) | `/rest/web_scrape` | JSON |
| `WebReader` | POST (JSON) | `/rest/web_reader` | JSON |
| `WebMap` | POST (JSON) | `/rest/web_map` | JSON |
| `WebLinks` | POST (JSON) | `/rest/web_links` | JSON |
| `WebMetadata` | POST (JSON) | `/rest/web_metadata` | JSON |
| `WebSitemap` | POST (JSON) | `/rest/web_sitemap` | JSON |
| `WebParsePdf` | POST (JSON) | `/rest/web_parse_pdf` | JSON |
| `WebDiff` | POST (JSON) | `/rest/web_diff` | JSON |
| `WebExtract` | POST (JSON) | `/rest/web_extract` | JSON |
| `WebSiteSearch` | POST (JSON) | `/rest/web_site_search` | JSON |
| `WebSearch` | POST (JSON) | `/rest/web_search` | JSON |
| `WebCrawl` | POST (JSON) | `/rest/web_crawl` | JSON |
| `WebBatchScrape` | POST (JSON) | `/rest/web_batch_scrape` | JSON |
| `PriceWatch` | POST (JSON) | `/rest/price_watch` | JSON |
| `SubsidyProgram` | POST (JSON) | `/rest/subsidy_program` | JSON |
| `CompanyNews` | POST (JSON) | `/rest/company_news` | JSON |
| `RealestateNews` | POST (JSON) | `/rest/realestate_news` | JSON |
| `GetWebJob` | GET | `/rest/web_jobs/status` | JSON |
| `WebLlmstxt` | POST (JSON) | `/rest/web_llmstxt` | JSON |
| `WebResearch` | POST (JSON) | `/rest/web_research` | JSON |
| `FirecrawlScrape` | POST (JSON) | `/rest/v1/scrape` | JSON |
| `FirecrawlMap` | POST (JSON) | `/rest/v1/map` | JSON |
| `FirecrawlCrawl` | POST (JSON) | `/rest/v1/crawl` | JSON |
| `FirecrawlSearch` | POST (JSON) | `/rest/v1/search` | JSON |
| `FirecrawlBatchScrape` | POST (JSON) | `/rest/v1/batch/scrape` | JSON |
| `FirecrawlExtract` | POST (JSON) | `/rest/v1/extract` | JSON |
| `JinaSearch` | GET | `/rest/jina/search` | JSON |
| `FirecrawlLlmstxt` | POST (JSON) | `/rest/v2/llmstxt` | JSON |
| `FirecrawlDeepResearch` | POST (JSON) | `/rest/v2/deep-research` | JSON |
| `JinaReaderPost` | POST (JSON) | `/rest/r` | JSON |
| `JinaDeepSearch` | POST (JSON) | `/rest/deepsearch/v1/chat/completions` | JSON |
| `PublicPrice` | POST (JSON) | `/rest/public_price` | JSON |
| `CourtAuctionAddress` | POST (JSON) | `/rest/court_auction_address` | JSON |
| `CourtAuctionEstimate` | POST (JSON) | `/rest/court_auction_estimate` | JSON |
| `CourtAuctionStats` | POST (JSON) | `/rest/court_auction_stats` | JSON |
| `CourtAuctionMarket` | POST (JSON) | `/rest/court_auction_market` | JSON |
| `CourtAuctionRights` | POST (JSON) | `/rest/court_auction_rights` | JSON |
| `CourtAuctionReport` | POST (JSON) | `/rest/court_auction_report` | JSON |
| `CourtAuctionAi` | POST (JSON) | `/rest/court_auction_ai` | JSON |
| `CourtAuctionBidCalc` | POST (JSON) | `/rest/court_auction_bid_calc` | JSON |
| `CourtAuctionBatch` | POST (JSON) | `/rest/court_auction_batch` | JSON |
| `CourtAuctionBrief` | POST (JSON) | `/rest/court_auction_brief` | JSON |
| `CourtAuctionRecommend` | POST (JSON) | `/rest/court_auction_recommend` | JSON |
| `CourtAuctionCompare` | POST (JSON) | `/rest/court_auction_compare` | JSON |
| `CourtAuctionInvestment` | POST (JSON) | `/rest/court_auction_investment` | JSON |
| `CourtAuctionMarketReport` | POST (JSON) | `/rest/court_auction_market_report` | JSON |
| `Geocode` | POST (JSON) | `/rest/geocode` | JSON |
| `BizSearchPro` | POST (JSON) | `/rest/biz_search_pro` | JSON |
| `BizSearchMarketing` | POST (JSON) | `/rest/biz_search_marketing` | JSON |
| `BizSearchMobile` | POST (JSON) | `/rest/biz_search_mobile` | JSON |
| `BizSearchEmail` | POST (JSON) | `/rest/biz_search_email` | JSON |
| `BizSearchSeller` | POST (JSON) | `/rest/biz_search_seller` | JSON |
| `BizSearchFresh` | POST (JSON) | `/rest/biz_search_fresh` | JSON |
| `BizSearchClosed` | POST (JSON) | `/rest/biz_search_closed` | JSON |
| `BizSearchFood` | POST (JSON) | `/rest/biz_search_food` | JSON |
| `BizSearchCafe` | POST (JSON) | `/rest/biz_search_cafe` | JSON |
| `BizSearchMedical` | POST (JSON) | `/rest/biz_search_medical` | JSON |
| `BizSearchBeauty` | POST (JSON) | `/rest/biz_search_beauty` | JSON |
| `BizSearchAcademy` | POST (JSON) | `/rest/biz_search_academy` | JSON |
| `BizSearchFactory` | POST (JSON) | `/rest/biz_search_factory` | JSON |
| `BizSearchIt` | POST (JSON) | `/rest/biz_search_it` | JSON |
| `BizSearchConstruction` | POST (JSON) | `/rest/biz_search_construction` | JSON |
| `BizSearchRealty` | POST (JSON) | `/rest/biz_search_realty` | JSON |
| `BizSearchRegion` | POST (JSON) | `/rest/biz_search_region` | JSON |
| `BizSearchNearby` | POST (JSON) | `/rest/biz_search_nearby` | JSON |
| `BizSearchScale` | POST (JSON) | `/rest/biz_search_scale` | JSON |
| `BizSearchFinance` | POST (JSON) | `/rest/biz_search_finance` | JSON |
| `BizSearchVenture` | POST (JSON) | `/rest/biz_search_venture` | JSON |
| `BizSearchProcurement` | POST (JSON) | `/rest/biz_search_procurement` | JSON |
| `BizSearchStats` | POST (JSON) | `/rest/biz_search_stats` | JSON |
| `BizPackageLead` | POST (JSON) | `/rest/biz_package_lead` | JSON |
| `BizPackageCompany` | POST (JSON) | `/rest/biz_package_company` | JSON |
| `BizPackageRegion` | POST (JSON) | `/rest/biz_package_region` | JSON |
| `BizBulkMatch` | POST (JSON) | `/rest/biz_bulk_match` | JSON |
| `BizAddressHistory` | POST (JSON) | `/rest/biz_address_history` | JSON |
| `BizWorkforce` | POST (JSON) | `/rest/biz_workforce` | JSON |
| `BizBidProfile` | POST (JSON) | `/rest/biz_bid_profile` | JSON |
| `BizChangeFeed` | POST (JSON) | `/rest/biz_change_feed` | JSON |
| `BizDataFile` | POST (JSON) | `/rest/biz_data_file` | JSON |
| `VehicleVin` | POST (JSON) | `/rest/vehicle_vin` | JSON |
| `VehicleMaintenanceKit` | POST (JSON) | `/rest/vehicle_maintenance_kit` | JSON |
| `IpIntel` | POST (JSON) | `/rest/ip_intel` | JSON |
| `RequestFamilyCertBasic` | POST (JSON) | `/rest/req_family_cert_basic` | JSON |
| `RequestFamilyCertFamily` | POST (JSON) | `/rest/req_family_cert_family` | JSON |
| `RequestFamilyCertMarriage` | POST (JSON) | `/rest/req_family_cert_marriage` | JSON |
| `RequestFamilyCertBasicDetail` | POST (JSON) | `/rest/req_family_cert_basic_detail` | JSON |
| `RequestFamilyCertFamilyDetail` | POST (JSON) | `/rest/req_family_cert_family_detail` | JSON |
| `RequestFamilyCertMarriageDetail` | POST (JSON) | `/rest/req_family_cert_marriage_detail` | JSON |
| `RequestFamilyCertAdoption` | POST (JSON) | `/rest/req_family_cert_adoption` | JSON |
| `RequestFamilyCertAdoptionDetail` | POST (JSON) | `/rest/req_family_cert_adoption_detail` | JSON |
| `RequestFamilyCertFullAdoption` | POST (JSON) | `/rest/req_family_cert_full_adoption` | JSON |
| `RequestFamilyCertFullAdoptionDetail` | POST (JSON) | `/rest/req_family_cert_full_adoption_detail` | JSON |
| `RequestNhisPaymentCertificate` | POST (JSON) | `/rest/req_nhis_payment_certificate` | JSON |
| `RequestWithholdingSubmitHistory` | POST (JSON) | `/rest/req_withholding_submit_history` | JSON |
| `RequestWageIncomeStatement` | POST (JSON) | `/rest/req_wage_income_statement` | JSON |
| `RequestVehicleOwnerVerify` | POST (JSON) | `/rest/req_vehicle_owner_verify` | JSON |
| `RequestImmigrationFactCert` | POST (JSON) | `/rest/req_immigration_fact_cert` | JSON |
| `RequestNhisBundle` | POST (JSON) | `/rest/req_nhis_bundle` | JSON |
| `RequestFamilyCertBundle` | POST (JSON) | `/rest/req_family_cert_bundle` | JSON |
| `RequestNpsCertBundle` | POST (JSON) | `/rest/req_nps_cert_bundle` | JSON |
| `RequestNpsInsolvencyBundle` | POST (JSON) | `/rest/req_nps_insolvency_bundle` | JSON |
| `RequestPkgDriverHiringCheck` | POST (JSON) | `/rest/req_pkg_driver_hiring_check` | JSON |
| `RequestPkgCareerVerification` | POST (JSON) | `/rest/req_pkg_career_verification` | JSON |
| `RequestPkgYearEndTaxCheck` | POST (JSON) | `/rest/req_pkg_year_end_tax_check` | JSON |
| `RequestPkgPersonalRehabilitationCheck` | POST (JSON) | `/rest/req_pkg_personal_rehabilitation_check` | JSON |
| `RequestPkgBusinessLoanCheck` | POST (JSON) | `/rest/req_pkg_business_loan_check` | JSON |
| `RequestPkgBusinessClosureCheck` | POST (JSON) | `/rest/req_pkg_business_closure_check` | JSON |
| `RequestPkgRentalEligibilityCheck` | POST (JSON) | `/rest/req_pkg_rental_eligibility_check` | JSON |
| `RequestPkgTrafficAccidentCheck` | POST (JSON) | `/rest/req_pkg_traffic_accident_check` | JSON |
| `RequestPkgHealthcareCheck` | POST (JSON) | `/rest/req_pkg_healthcare_check` | JSON |
| `RequestPkgVatFilingCheck` | POST (JSON) | `/rest/req_pkg_vat_filing_check` | JSON |
| `RequestPkgFranchiseSalesCheck` | POST (JSON) | `/rest/req_pkg_franchise_sales_check` | JSON |
| `RequestPkgCounterpartyDocsCheck` | POST (JSON) | `/rest/req_pkg_counterparty_docs_check` | JSON |
| `VehicleTotalCheck` | POST (JSON) | `/rest/pkg_vehicle_total_check` | JSON |
| `RealestateTotalCheck` | POST (JSON) | `/rest/pkg_realestate_total_check` | JSON |
| `ThreatIpCheck` | POST (JSON) | `/rest/threat_ip_check` | JSON |
| `ThreatWalletCheck` | POST (JSON) | `/rest/threat_wallet_check` | JSON |
| `ThreatPhoneCheck` | POST (JSON) | `/rest/threat_phone_check` | JSON |
| `ThreatIpList` | POST (JSON) | `/rest/threat_ip_list` | JSON |
| `IpThreat` | POST (JSON) | `/rest/ip_threat` | JSON |
| `IpThreatBulk` | POST (JSON) | `/rest/ip_threat/bulk` | JSON |
| `IpThreatFeed` | POST (JSON) | `/rest/ip_threat/feed` | JSON |
| `RegistryAiAnalysis` | POST (JSON) | `/rest/registry_ai_analysis` | JSON 또는 파일 / JSON or file |
| `RegistryRealestateAi` | POST (JSON) | `/rest/registry_realestate_ai` | JSON 또는 파일 / JSON or file |
| `CourtAuctionRightsAiRequest` | POST (JSON) | `/rest/court_auction_rights_ai/request` | JSON |
| `CourtAuctionRightsAiResult` | POST (JSON) | `/rest/court_auction_rights_ai/result` | JSON 또는 파일 / JSON or file |
| `CourtAuctionRightsAi` | POST (JSON) | `/rest/court_auction_rights_ai` | JSON 또는 파일 / JSON or file |
| `CourtAuctionTotalAiRequest` | POST (JSON) | `/rest/court_auction_total_ai/request` | JSON |
| `CourtAuctionTotalAiResult` | POST (JSON) | `/rest/court_auction_total_ai/result` | JSON 또는 파일 / JSON or file |
| `CourtAuctionTotalAi` | POST (JSON) | `/rest/court_auction_total_ai` | JSON 또는 파일 / JSON or file |
| `DartFinancialTrend` | POST (JSON) | `/rest/dart_financial_trend` | JSON |
| `DartOwnership` | POST (JSON) | `/rest/dart_ownership` | JSON |
| `DartCompanyReport` | POST (JSON) | `/rest/dart_company_report` | JSON |
| `RegistryRisk` | POST (JSON) | `/rest/registry_risk` | JSON |
| `LeaseSafetyCheck` | POST (JSON) | `/rest/lease_safety_check` | JSON |
| `CounterpartyComplianceReport` | POST (JSON) | `/rest/counterparty_compliance_report` | JSON |
| `NaverRank` | POST (JSON) | `/rest/naver_rank` | JSON |
| `JobPostings` | POST (JSON) | `/rest/job_postings` | JSON |
| `HiringSignal` | POST (JSON) | `/rest/hiring_signal` | JSON |
| `UsedCarPrice` | POST (JSON) | `/rest/used_car_price` | JSON |
| `CarMarketTrend` | POST (JSON) | `/rest/car_market_trend` | JSON |
| `AptSchool` | POST (JSON) | `/rest/apt_school` | JSON |
| `CommercialZone` | POST (JSON) | `/rest/commercial_zone` | JSON |
| `AuctionInsight` | POST (JSON) | `/rest/auction_insight` | JSON |
| `CallApi` | POST (JSON) | `/rest/` | JSON 또는 파일 / JSON or file |
| `RequestNhisPremiumArrearsCheck` | POST (JSON) | `/rest/req_nhis_premium_arrears_check` | JSON |
| `RequestVehicleStatusCheck` | POST (JSON) | `/rest/req_vehicle_status_check` | JSON |
| `RequestVehicleCommercialCheck` | POST (JSON) | `/rest/req_vehicle_commercial_check` | JSON |
| `RequestVehicleVinMatch` | POST (JSON) | `/rest/req_vehicle_vin_match` | JSON |
| `RequestVehicleInspectionDue` | POST (JSON) | `/rest/req_vehicle_inspection_due` | JSON |
| `RequestVehicleLienCheck` | POST (JSON) | `/rest/req_vehicle_lien_check` | JSON |
| `RequestVehicleTaxCheck` | POST (JSON) | `/rest/req_vehicle_tax_check` | JSON |
| `RequestVehicleInsuranceCheck` | POST (JSON) | `/rest/req_vehicle_insurance_check` | JSON |
| `RequestVehicleTuningCheck` | POST (JSON) | `/rest/req_vehicle_tuning_check` | JSON |
| `RequestVehicleTotalLossCheck` | POST (JSON) | `/rest/req_vehicle_total_loss_check` | JSON |
| `RequestLocalTaxArrearsCheck` | POST (JSON) | `/rest/req_local_tax_arrears_check` | JSON |
| `RequestLandlordTaxArrearsCheck` | POST (JSON) | `/rest/req_landlord_tax_arrears_check` | JSON |
| `RequestBuildingOwnerMatch` | POST (JSON) | `/rest/req_building_owner_match` | JSON |
| `RegistryCaseStatus` | POST (JSON) | `/rest/registry_case_status` | JSON |
| `SanctionsScreening` | POST (JSON) | `/rest/sanctions_screening` | JSON |
| `GeoIntelPopulation` | POST (JSON) | `/rest/geo_intel_population` | JSON |
| `GeoIntelHousehold` | POST (JSON) | `/rest/geo_intel_household` | JSON |
| `GeoIntelCompany` | POST (JSON) | `/rest/geo_intel_company` | JSON |
| `GeoIntelBoundary` | POST (JSON) | `/rest/geo_intel_boundary` | JSON |
| `GeoIntelTranscoord` | POST (JSON) | `/rest/geo_intel_transcoord` | JSON |
| `GeoIntelReverse` | POST (JSON) | `/rest/geo_intel_reverse` | JSON |
| `GeoIntelLivingPop` | POST (JSON) | `/rest/geo_intel_living_pop` | JSON |
| `GeoIntelLivingPopDistrict` | POST (JSON) | `/rest/geo_intel_living_pop_district` | JSON |
| `GeoIntelEstSales` | POST (JSON) | `/rest/geo_intel_est_sales` | JSON |
| `GeoIntelSubwayFlow` | POST (JSON) | `/rest/geo_intel_subway_flow` | JSON |
| `BizDensity` | POST (JSON) | `/rest/biz_density` | JSON |
| `BizIndustryMix` | POST (JSON) | `/rest/biz_industry_mix` | JSON |
| `BizOpenClose` | POST (JSON) | `/rest/biz_open_close` | JSON |
| `BizCompetitors` | POST (JSON) | `/rest/biz_competitors` | JSON |
| `BizVacancyScan` | POST (JSON) | `/rest/biz_vacancy_scan` | JSON |
| `BizStatusLookup` | POST (JSON) | `/rest/biz_status_lookup` | JSON |
| `BizSurvivalStats` | POST (JSON) | `/rest/biz_survival_stats` | JSON |
| `BizCompare` | POST (JSON) | `/rest/biz_compare` | JSON |
| `BizHeatGrid` | POST (JSON) | `/rest/biz_heat_grid` | JSON |
| `BizNewStores` | POST (JSON) | `/rest/biz_new_stores` | JSON |
| `AuctionLocationBrief` | POST (JSON) | `/rest/auction_location_brief` | JSON |
| `BuildingAreaCheck` | POST (JSON) | `/rest/building_area_check` | JSON |
| `LandZoningCheck` | POST (JSON) | `/rest/land_zoning_check` | JSON |
| `BuildingSeismicCheck` | POST (JSON) | `/rest/building_seismic_check` | JSON |
| `BuildingParkingElevatorCheck` | POST (JSON) | `/rest/building_parking_elevator_check` | JSON |
| `AccountHolderMatch` | POST (JSON) | `/rest/account_holder_match` | JSON |
| `BuildingProfileAutofill` | POST (JSON) | `/rest/building_profile_autofill` | JSON |
| `BizInvoiceReady` | POST (JSON) | `/rest/biz_invoice_ready` | JSON |
| `BizRegistrySummary` | POST (JSON) | `/rest/biz_registry_summary` | JSON |
| `BizMonthlySalesEstimate` | POST (JSON) | `/rest/biz_monthly_sales_estimate` | JSON |
| `WebPageDiffCheck` | POST (JSON) | `/rest/web_page_diff_check` | JSON |
| `JeonseRatioCheck` | POST (JSON) | `/rest/jeonse_ratio_check` | JSON |
| `BizDensityCheck` | POST (JSON) | `/rest/biz_density_check` | JSON |
| `VinDecodeCheck` | POST (JSON) | `/rest/vin_decode_check` | JSON |
| `TireSizeMatch` | POST (JSON) | `/rest/tire_size_match` | JSON |
| `WebhookSignatureVerify` | POST (JSON) | `/rest/webhook_signature_verify` | JSON |
| `BusinessDocValid` | POST (JSON) | `/rest/business_doc_valid` | JSON |
| `DocStructReady` | POST (JSON) | `/rest/doc_struct_ready` | JSON |
| `DocSchemaExtract` | POST (JSON) | `/rest/doc_schema_extract` | JSON |
| `ContractClauseExtract` | POST (JSON) | `/rest/contract_clause_extract` | JSON |
| `TextTranslate` | POST (JSON) | `/rest/text_translate` | JSON |
| `TextEmbedding` | POST (JSON) | `/rest/text_embedding` | JSON |
| `AptPriceTrend` | POST (JSON) | `/rest/apt_price_trend` | JSON |
| `SeoulPoptimeReport` | POST (JSON) | `/rest/seoul_poptime_report` | JSON |
| `SeoulPopCompare` | POST (JSON) | `/rest/seoul_pop_compare` | JSON |
| `SeoulPopTrend` | POST (JSON) | `/rest/seoul_pop_trend` | JSON |
| `GeoAgeStructure` | POST (JSON) | `/rest/geo_age_structure` | JSON |
| `GeoExtinctionIndex` | POST (JSON) | `/rest/geo_extinction_index` | JSON |
| `SeoulSubwayCrowdCheck` | POST (JSON) | `/rest/seoul_subway_crowd_check` | JSON |
| `SeoulPopEveningCheck` | POST (JSON) | `/rest/seoul_pop_evening_check` | JSON |
| `BizOpenCloseCheck` | POST (JSON) | `/rest/biz_open_close_check` | JSON |
| `BizSurvivalCheck` | POST (JSON) | `/rest/biz_survival_check` | JSON |
| `BizVacancyCheck` | POST (JSON) | `/rest/biz_vacancy_check` | JSON |
| `BizStatusCheck` | POST (JSON) | `/rest/biz_status_check` | JSON |
| `BizAreaCompare` | POST (JSON) | `/rest/biz_area_compare` | JSON |
| `BizNewStoresCheck` | POST (JSON) | `/rest/biz_new_stores_check` | JSON |
| `TollFare` | POST (JSON) | `/rest/toll_fare` | JSON |
| `ChargingStation` | POST (JSON) | `/rest/charging_station` | JSON |
| `CorpOutlineLookup` | POST (JSON) | `/rest/corp_outline_lookup` | JSON |
| `BizLicenseLookup` | POST (JSON) | `/rest/biz_license_lookup` | JSON |
| `BidContractLookup` | POST (JSON) | `/rest/bid_contract_lookup` | JSON |
| `IpGeoBasic` | POST (JSON) | `/rest/ip_geo_basic` | JSON |
| `IpGeoDetail` | POST (JSON) | `/rest/ip_geo_detail` | JSON |
| `IpAsn` | POST (JSON) | `/rest/ip_asn` | JSON |
| `IpIsp` | POST (JSON) | `/rest/ip_isp` | JSON |
| `IpDomain` | POST (JSON) | `/rest/ip_domain` | JSON |
| `IpConnectionType` | POST (JSON) | `/rest/ip_connection_type` | JSON |
| `IpNetwork` | POST (JSON) | `/rest/ip_network` | JSON |
| `IpGeoConfidence` | POST (JSON) | `/rest/ip_geo_confidence` | JSON |
| `IpEuCheck` | POST (JSON) | `/rest/ip_eu_check` | JSON |
| `IpCompany` | POST (JSON) | `/rest/ip_company` | JSON |
| `IpVpnCheck` | POST (JSON) | `/rest/ip_vpn_check` | JSON |
| `IpProxyCheck` | POST (JSON) | `/rest/ip_proxy_check` | JSON |
| `IpHostingCheck` | POST (JSON) | `/rest/ip_hosting_check` | JSON |
| `IpTorCheck` | POST (JSON) | `/rest/ip_tor_check` | JSON |
| `IpAnonymous` | POST (JSON) | `/rest/ip_anonymous` | JSON |
| `IpRiskScore` | POST (JSON) | `/rest/ip_risk_score` | JSON |
| `IpRegionPolicy` | POST (JSON) | `/rest/ip_region_policy` | JSON |
| `IpBotLikelihood` | POST (JSON) | `/rest/ip_bot_likelihood` | JSON |
| `IpGeoBatch` | POST (JSON) | `/rest/ip_geo_batch` | JSON |
| `ImageQuote` | POST (JSON) | `/rest/image-generation/quote` | JSON |
| `DocStruct` | POST (JSON) | `/rest/doc_struct` | JSON |
| `Transfer1won` | POST | `/rest/transfer_1won` | JSON |
| `AccountRealname` | POST | `/rest/account_realname` | JSON |
| `BankCode` | POST | `/rest/bank_code` | JSON |
| `SeominLoanProducts` | POST (JSON) | `/rest/seomin_loan_products` | JSON |
| `FundProducts` | POST (JSON) | `/rest/fund_products` | JSON |
| `DisclosureInfo` | POST (JSON) | `/rest/disclosure_info` | JSON |
| `StockIssuance` | POST (JSON) | `/rest/stock_issuance` | JSON |
| `GovernanceDisclosure` | POST (JSON) | `/rest/governance_disclosure` | JSON |
| `MarketOtherDisclosure` | POST (JSON) | `/rest/market_other_disclosure` | JSON |
| `RetirementPensionProducts` | POST (JSON) | `/rest/retirement_pension_products` | JSON |
| `VariableInsuranceProducts` | POST (JSON) | `/rest/variable_insurance_products` | JSON |
| `MarketStatistics` | POST (JSON) | `/rest/market_statistics` | JSON |
| `DerivativeStatistics` | POST (JSON) | `/rest/derivative_statistics` | JSON |
| `TradeFxRate` | POST (JSON) | `/rest/trade_fx_rate` | JSON |
| `RentLoanRate` | POST (JSON) | `/rest/rent_loan_rate` | JSON |
| `RentLoanRateBySegment` | POST (JSON) | `/rest/rent_loan_rate_by_segment` | JSON |
| `ULoanRate` | POST (JSON) | `/rest/u_loan_rate` | JSON |
| `MortgageSalesByRegion` | POST (JSON) | `/rest/mortgage_sales_by_region` | JSON |
| `CorpFinancialStatements` | POST (JSON) | `/rest/corp_financial_statements` | JSON |
| `LoanInterestRate` | POST | `/rest/loan_interest_rate` | JSON |
| `IntlInterestRate` | POST | `/rest/intl_interest_rate` | JSON |
| `IdentiCard1` | POST | `/rest/identi_card/1` | JSON |
| `IdentiCard2` | POST | `/rest/identi_card/2` | JSON |
| `IdentiCard3` | POST | `/rest/identi_card/3` | JSON |
| `IdentiCard4` | POST | `/rest/identi_card/4` | JSON |
| `IdentiCard5` | POST | `/rest/identi_card/5` | JSON |
| `IdentiCardImage1` | POST | `/rest/identi_card_image/1` | JSON |
| `IdentiCardImage2` | POST | `/rest/identi_card_image/2` | JSON |
| `IdentiCardImage3` | POST | `/rest/identi_card_image/3` | JSON |
| `IdentiCardImage4` | POST | `/rest/identi_card_image/4` | JSON |
| `IdentiCardImage5` | POST | `/rest/identi_card_image/5` | JSON |
| `NameRrnAuth` | POST | `/rest/name_rrn_auth` | JSON |
| `PaymentCardOcr` | POST | `/rest/payment_card_ocr` | JSON |
| `OcrIdenti1` | POST | `/rest/ocr_identi1` | JSON |
| `OcrIdenti2` | POST | `/rest/ocr_identi2` | JSON |
| `OcrIdenti3` | POST | `/rest/ocr_identi3` | JSON |
| `OcrIdenti4` | POST | `/rest/ocr_identi4` | JSON |
| `OcrIdenti5` | POST | `/rest/ocr_identi5` | JSON |
| `LandRtPrice` | POST | `/rest/land_rt_price` | JSON |
| `RequestPccc` | POST | `/rest/req_pccc` | JSON |
| `GetCarFlooding` | POST | `/rest/get_car_flooding` | JSON |
| `GetCarScrap` | POST | `/rest/get_car_scrap` | JSON |
| `VehicleParts` | POST | `/rest/vehicle_parts` | JSON |
| `VehiclePart` | POST | `/rest/vehicle_part` | JSON |
| `VehiclePartFit` | POST | `/rest/vehicle_part_fit` | JSON |
| `EmailRiskBatch` | POST (JSON) | `/rest/email_risk_batch` | JSON |
| `CheckSpamNumber` | POST | `/rest/check_spam_number` | JSON |
| `Info` | POST | `/rest/info` | JSON |
| `DebarredCompany` | POST | `/rest/debarred_company` | JSON |
| `LandInfo` | POST | `/rest/land_info` | JSON |
| `TaxCertVerify` | POST | `/rest/tax_cert_verify` | JSON |
| `TaxInvoiceThirdPartyCheck` | POST | `/rest/tax_invoice_third_party_check` | JSON |
| `StdPriceCommercial` | POST | `/rest/std_price_commercial` | JSON |
| `BuildingStdValue` | POST | `/rest/building_std_value` | JSON |
| `HouseMarketValue` | POST | `/rest/house_market_value` | JSON |
| `PropertyTradeCases` | POST | `/rest/property_trade_cases` | JSON |
| `GeoSiteScore` | POST | `/rest/geo_site_score` | JSON |
| `GeoAddressCleanup` | POST | `/rest/geo_address_cleanup` | JSON |
| `RequestBuildingRegister` | POST | `/rest/req_building_register` | JSON |
| `RequestCashReceiptIssue` | POST | `/rest/req_cash_receipt_issue` | JSON |
| `RequestCashReceiptCancel` | POST | `/rest/req_cash_receipt_cancel` | JSON |
| `RequestCashReceiptAmend` | POST | `/rest/req_cash_receipt_amend` | JSON |
| `RequestCashReceiptList` | POST | `/rest/req_cash_receipt_list` | JSON |
| `RequestIncomeByPayer` | POST | `/rest/req_income_by_payer` | JSON |
| `RequestIncomeDataCheck` | POST | `/rest/req_income_data_check` | JSON |
| `RequestTaxPaymentHistory` | POST | `/rest/req_tax_payment_history` | JSON |
| `RequestKbAccountList` | POST | `/rest/req_kb_account_list` | JSON |
| `RequestKbTransactionHistory` | POST | `/rest/req_kb_transaction_history` | JSON |
| `RequestKbBizAccountList` | POST | `/rest/req_kb_biz_account_list` | JSON |
| `RequestKbBizTransactionHistory` | POST | `/rest/req_kb_biz_transaction_history` | JSON |
| `RequestIbkAccountList` | POST | `/rest/req_ibk_account_list` | JSON |
| `RequestIbkTransactionHistory` | POST | `/rest/req_ibk_transaction_history` | JSON |
| `RequestIbkBizAccountList` | POST | `/rest/req_ibk_biz_account_list` | JSON |
| `RequestIbkBizTransactionHistory` | POST | `/rest/req_ibk_biz_transaction_history` | JSON |
| `RequestHanaAccountList` | POST | `/rest/req_hana_account_list` | JSON |
| `RequestHanaTransactionHistory` | POST | `/rest/req_hana_transaction_history` | JSON |
| `RequestHanaBizAccountList` | POST | `/rest/req_hana_biz_account_list` | JSON |
| `RequestHanaBizTransactionHistory` | POST | `/rest/req_hana_biz_transaction_history` | JSON |
| `RequestNhAccountList` | POST | `/rest/req_nh_account_list` | JSON |
| `RequestNhTransactionHistory` | POST | `/rest/req_nh_transaction_history` | JSON |
| `RequestKbAccountDetail` | POST | `/rest/req_kb_account_detail` | JSON |
| `RequestKbBizAccountDetail` | POST | `/rest/req_kb_biz_account_detail` | JSON |
| `RequestIbkAccountDetail` | POST | `/rest/req_ibk_account_detail` | JSON |
| `RequestIbkBizAccountDetail` | POST | `/rest/req_ibk_biz_account_detail` | JSON |
| `RequestHanaAccountDetail` | POST | `/rest/req_hana_account_detail` | JSON |
| `RequestHanaBizAccountDetail` | POST | `/rest/req_hana_biz_account_detail` | JSON |
| `RequestNhAccountDetail` | POST | `/rest/req_nh_account_detail` | JSON |
| `RequestKbTransferLimit` | POST | `/rest/req_kb_transfer_limit` | JSON |
| `RequestKbBizTransferLimit` | POST | `/rest/req_kb_biz_transfer_limit` | JSON |
| `RequestIbkTransferLimit` | POST | `/rest/req_ibk_transfer_limit` | JSON |
| `RequestIbkBizTransferLimit` | POST | `/rest/req_ibk_biz_transfer_limit` | JSON |
| `RequestHanaTransferLimit` | POST | `/rest/req_hana_transfer_limit` | JSON |
| `RequestHanaBizTransferLimit` | POST | `/rest/req_hana_biz_transfer_limit` | JSON |
| `RequestNhTransferLimit` | POST | `/rest/req_nh_transfer_limit` | JSON |
| `RequestKbPassbookCopy` | POST | `/rest/req_kb_passbook_copy` | JSON |
| `RequestKbBizPassbookCopy` | POST | `/rest/req_kb_biz_passbook_copy` | JSON |
| `RequestIbkPassbookCopy` | POST | `/rest/req_ibk_passbook_copy` | JSON |
| `RequestIbkBizPassbookCopy` | POST | `/rest/req_ibk_biz_passbook_copy` | JSON |
| `RequestHanaPassbookCopy` | POST | `/rest/req_hana_passbook_copy` | JSON |
| `RequestHanaBizPassbookCopy` | POST | `/rest/req_hana_biz_passbook_copy` | JSON |
| `RequestNhPassbookCopy` | POST | `/rest/req_nh_passbook_copy` | JSON |
| `RequestKbBankBundle` | POST | `/rest/req_kb_bank_bundle` | JSON |
| `RequestKbBizBankBundle` | POST | `/rest/req_kb_biz_bank_bundle` | JSON |
| `RequestIbkBankBundle` | POST | `/rest/req_ibk_bank_bundle` | JSON |
| `RequestIbkBizBankBundle` | POST | `/rest/req_ibk_biz_bank_bundle` | JSON |
| `RequestHanaBankBundle` | POST | `/rest/req_hana_bank_bundle` | JSON |
| `RequestHanaBizBankBundle` | POST | `/rest/req_hana_biz_bank_bundle` | JSON |
| `RequestShinhanBizAccountList` | POST | `/rest/req_shinhan_biz_account_list` | JSON |
| `RequestShinhanBizTransactionHistory` | POST | `/rest/req_shinhan_biz_transaction_history` | JSON |
| `RequestShinhanBizAccountDetail` | POST | `/rest/req_shinhan_biz_account_detail` | JSON |
| `RequestShinhanBizPassbookCopy` | POST | `/rest/req_shinhan_biz_passbook_copy` | JSON |
| `RequestShinhanBizBankBundle` | POST | `/rest/req_shinhan_biz_bank_bundle` | JSON |
| `RequestNhBankBundle` | POST | `/rest/req_nh_bank_bundle` | JSON |
| `RequestShinhanBizTransferLimit` | POST | `/rest/req_shinhan_biz_transfer_limit` | JSON |
| `RequestWooriBizTransferLimit` | POST | `/rest/req_woori_biz_transfer_limit` | JSON |
| `RequestNhBizTransferLimit` | POST | `/rest/req_nh_biz_transfer_limit` | JSON |
| `RequestBccardBizCardLimit` | POST | `/rest/req_bccard_biz_card_limit` | JSON |
| `RequestShinhancardBizCardLimit` | POST | `/rest/req_shinhancard_biz_card_limit` | JSON |
| `RequestHanacardBizCardLimit` | POST | `/rest/req_hanacard_biz_card_limit` | JSON |
| `RequestHanaBizCardLimit` | POST | `/rest/req_hana_biz_card_limit` | JSON |
| `RequestWooriBizCardLimit` | POST | `/rest/req_woori_biz_card_limit` | JSON |
| `RequestShinhanBizCardLimit` | POST | `/rest/req_shinhan_biz_card_limit` | JSON |
| `RequestLottecardBizCardList` | POST | `/rest/req_lottecard_biz_card_list` | JSON |
| `RequestLottecardBizTransactionHistory` | POST | `/rest/req_lottecard_biz_transaction_history` | JSON |
| `RequestLottecardBizCardLimit` | POST | `/rest/req_lottecard_biz_card_limit` | JSON |
| `RequestSamsungcardBizCardList` | POST | `/rest/req_samsungcard_biz_card_list` | JSON |
| `RequestSamsungcardBizTransactionHistory` | POST | `/rest/req_samsungcard_biz_transaction_history` | JSON |
| `RequestSamsungcardBizCardLimit` | POST | `/rest/req_samsungcard_biz_card_limit` | JSON |
| `RequestWooricardBizCardList` | POST | `/rest/req_wooricard_biz_card_list` | JSON |
| `RequestWooricardBizTransactionHistory` | POST | `/rest/req_wooricard_biz_transaction_history` | JSON |
| `RequestWooricardBizCardLimit` | POST | `/rest/req_wooricard_biz_card_limit` | JSON |
| `RequestNhcardBizCardList` | POST | `/rest/req_nhcard_biz_card_list` | JSON |
| `RequestNhcardBizTransactionHistory` | POST | `/rest/req_nhcard_biz_transaction_history` | JSON |
| `RequestNhcardBizCardLimit` | POST | `/rest/req_nhcard_biz_card_limit` | JSON |
| `RequestHyundaicardBizCardList` | POST | `/rest/req_hyundaicard_biz_card_list` | JSON |
| `RequestHyundaicardBizTransactionHistory` | POST | `/rest/req_hyundaicard_biz_transaction_history` | JSON |
| `RequestHyundaicardBizCardLimit` | POST | `/rest/req_hyundaicard_biz_card_limit` | JSON |
| `RequestWooriBizAccountList` | POST | `/rest/req_woori_biz_account_list` | JSON |
| `RequestWooriBizTransactionHistory` | POST | `/rest/req_woori_biz_transaction_history` | JSON |
| `RequestWooriBizAccountDetail` | POST | `/rest/req_woori_biz_account_detail` | JSON |
| `RequestNhBizAccountList` | POST | `/rest/req_nh_biz_account_list` | JSON |
| `RequestNhBizTransactionHistory` | POST | `/rest/req_nh_biz_transaction_history` | JSON |
| `RequestKbcardBizCardList` | POST | `/rest/req_kbcard_biz_card_list` | JSON |
| `RequestKbcardBizCardLimit` | POST | `/rest/req_kbcard_biz_card_limit` | JSON |
| `RequestKbcardBizCardDetail` | POST | `/rest/req_kbcard_biz_card_detail` | JSON |
| `RequestKbcardBizTransactionHistory` | POST | `/rest/req_kbcard_biz_transaction_history` | JSON |
| `RequestKbcardBizTransactionDetail` | POST | `/rest/req_kbcard_biz_transaction_detail` | JSON |
| `RequestKbcardBizStatement` | POST | `/rest/req_kbcard_biz_statement` | JSON |
| `RequestKbcardBizNextPayment` | POST | `/rest/req_kbcard_biz_next_payment` | JSON |
| `RequestKbcardBizOverdue` | POST | `/rest/req_kbcard_biz_overdue` | JSON |
| `RequestKbcardBizMonthlyUsage` | POST | `/rest/req_kbcard_biz_monthly_usage` | JSON |
| `RequestKbcardBizSlipHistory` | POST | `/rest/req_kbcard_biz_slip_history` | JSON |
| `RequestHanacardBizStatement` | POST | `/rest/req_hanacard_biz_statement` | JSON |
| `RequestHanacardBizNextPayment` | POST | `/rest/req_hanacard_biz_next_payment` | JSON |
| `RequestHanacardBizOverdue` | POST | `/rest/req_hanacard_biz_overdue` | JSON |
| `RequestHanacardBizMonthlyUsage` | POST | `/rest/req_hanacard_biz_monthly_usage` | JSON |
| `RequestHanacardBizSlipHistory` | POST | `/rest/req_hanacard_biz_slip_history` | JSON |
| `RequestShinhancardBizStatement` | POST | `/rest/req_shinhancard_biz_statement` | JSON |
| `RequestShinhancardBizNextPayment` | POST | `/rest/req_shinhancard_biz_next_payment` | JSON |
| `RequestShinhancardBizOverdue` | POST | `/rest/req_shinhancard_biz_overdue` | JSON |
| `RequestShinhancardBizMonthlyUsage` | POST | `/rest/req_shinhancard_biz_monthly_usage` | JSON |
| `RequestShinhancardBizSlipHistory` | POST | `/rest/req_shinhancard_biz_slip_history` | JSON |
| `RequestLottecardBizStatement` | POST | `/rest/req_lottecard_biz_statement` | JSON |
| `RequestLottecardBizNextPayment` | POST | `/rest/req_lottecard_biz_next_payment` | JSON |
| `RequestLottecardBizOverdue` | POST | `/rest/req_lottecard_biz_overdue` | JSON |
| `RequestLottecardBizMonthlyUsage` | POST | `/rest/req_lottecard_biz_monthly_usage` | JSON |
| `RequestLottecardBizSlipHistory` | POST | `/rest/req_lottecard_biz_slip_history` | JSON |
| `RequestWooricardBizStatement` | POST | `/rest/req_wooricard_biz_statement` | JSON |
| `RequestWooricardBizNextPayment` | POST | `/rest/req_wooricard_biz_next_payment` | JSON |
| `RequestWooricardBizOverdue` | POST | `/rest/req_wooricard_biz_overdue` | JSON |
| `RequestWooricardBizMonthlyUsage` | POST | `/rest/req_wooricard_biz_monthly_usage` | JSON |
| `RequestWooricardBizSlipHistory` | POST | `/rest/req_wooricard_biz_slip_history` | JSON |
| `RequestNhcardBizStatement` | POST | `/rest/req_nhcard_biz_statement` | JSON |
| `RequestNhcardBizNextPayment` | POST | `/rest/req_nhcard_biz_next_payment` | JSON |
| `RequestNhcardBizOverdue` | POST | `/rest/req_nhcard_biz_overdue` | JSON |
| `RequestNhcardBizMonthlyUsage` | POST | `/rest/req_nhcard_biz_monthly_usage` | JSON |
| `RequestNhcardBizSlipHistory` | POST | `/rest/req_nhcard_biz_slip_history` | JSON |
| `RequestHanacardBizTransactionDetail` | POST | `/rest/req_hanacard_biz_transaction_detail` | JSON |
| `RequestShinhancardBizTransactionDetail` | POST | `/rest/req_shinhancard_biz_transaction_detail` | JSON |
| `RequestLottecardBizTransactionDetail` | POST | `/rest/req_lottecard_biz_transaction_detail` | JSON |
| `RequestWooricardBizTransactionDetail` | POST | `/rest/req_wooricard_biz_transaction_detail` | JSON |
| `RequestNhcardBizTransactionDetail` | POST | `/rest/req_nhcard_biz_transaction_detail` | JSON |
| `RequestBccardBizTransactionDetail` | POST | `/rest/req_bccard_biz_transaction_detail` | JSON |
| `RequestWetaxHistory` | POST | `/rest/req_wetax_history` | JSON |
| `RequestNhBizAccountDetail` | POST | `/rest/req_nh_biz_account_detail` | JSON |
| `RequestNhBizPassbookCopy` | POST | `/rest/req_nh_biz_passbook_copy` | JSON |
| `RequestWooriBizPassbookCopy` | POST | `/rest/req_woori_biz_passbook_copy` | JSON |
| `RequestNhBizForeignAccountList` | POST | `/rest/req_nh_biz_foreign_account_list` | JSON |
| `RequestNhBizLoanAccountList` | POST | `/rest/req_nh_biz_loan_account_list` | JSON |
| `RequestWooriBizForeignAccountList` | POST | `/rest/req_woori_biz_foreign_account_list` | JSON |
| `RequestWooriBizLoanAccountList` | POST | `/rest/req_woori_biz_loan_account_list` | JSON |
| `RequestNhBizBankBundle` | POST | `/rest/req_nh_biz_bank_bundle` | JSON |
| `RequestWooriBizBankBundle` | POST | `/rest/req_woori_biz_bank_bundle` | JSON |
| `RequestBccardBizCardList` | POST | `/rest/req_bccard_biz_card_list` | JSON |
| `RequestBccardBizTransactionHistory` | POST | `/rest/req_bccard_biz_transaction_history` | JSON |
| `RequestShinhancardBizCardList` | POST | `/rest/req_shinhancard_biz_card_list` | JSON |
| `RequestShinhancardBizTransactionHistory` | POST | `/rest/req_shinhancard_biz_transaction_history` | JSON |
| `RequestPkgCorporateLoanCheck` | POST (JSON) | `/rest/req_pkg_corporate_loan_check` | JSON |
| `RequestPkgPhoneSaleCheck` | POST (JSON) | `/rest/req_pkg_phone_sale_check` | JSON |
| `RequestPkgPhoneRecycleCheck` | POST (JSON) | `/rest/req_pkg_phone_recycle_check` | JSON |
| `RequestPkgRentalCustomerCheck` | POST (JSON) | `/rest/req_pkg_rental_customer_check` | JSON |
| `RequestPkgRentalInstallCheck` | POST (JSON) | `/rest/req_pkg_rental_install_check` | JSON |
| `RequestPkgSellerOnboardingCheck` | POST (JSON) | `/rest/req_pkg_seller_onboarding_check` | JSON |
| `RequestPkgRentalBizCheck` | POST (JSON) | `/rest/req_pkg_rental_biz_check` | JSON |
| `ScourtCase` | POST | `/rest/scourt_case` | JSON |
| `RequestHanaBizCardList` | POST | `/rest/req_hana_biz_card_list` | JSON |
| `RequestHanaBizCardTransactionHistory` | POST | `/rest/req_hana_biz_card_transaction_history` | JSON |
| `RequestHanacardBizCardList` | POST | `/rest/req_hanacard_biz_card_list` | JSON |
| `RequestHanacardBizTransactionHistory` | POST | `/rest/req_hanacard_biz_transaction_history` | JSON |
| `RequestShinhanBizCardList` | POST | `/rest/req_shinhan_biz_card_list` | JSON |
| `RequestShinhanBizCardTransactionHistory` | POST | `/rest/req_shinhan_biz_card_transaction_history` | JSON |
| `RequestWooriBizCardList` | POST | `/rest/req_woori_biz_card_list` | JSON |
| `RequestIbkBizCardList` | POST | `/rest/req_ibk_biz_card_list` | JSON |
| `RequestIbkBizCardLimit` | POST | `/rest/req_ibk_biz_card_limit` | JSON |
| `RequestIbkBizCardTransactionHistory` | POST | `/rest/req_ibk_biz_card_transaction_history` | JSON |
| `RequestIbkBizCardTransactionDetail` | POST | `/rest/req_ibk_biz_card_transaction_detail` | JSON |
| `RequestIbkBizMonthlyUsage` | POST | `/rest/req_ibk_biz_monthly_usage` | JSON |
| `RequestIbkBizNextPayment` | POST | `/rest/req_ibk_biz_next_payment` | JSON |
| `RequestIbkBizStatement` | POST | `/rest/req_ibk_biz_statement` | JSON |
| `RequestIbkBizOverdue` | POST | `/rest/req_ibk_biz_overdue` | JSON |
| `RequestIbkBizSlipHistory` | POST | `/rest/req_ibk_biz_slip_history` | JSON |
| `RequestIbkBizTransitHistory` | POST | `/rest/req_ibk_biz_transit_history` | JSON |
| `RequestLocalTaxPayment` | POST | `/rest/req_local_tax_payment` | JSON |
| `RequestPolicePenalty` | POST | `/rest/req_police_penalty` | JSON |
| `RequestMortgageLoan` | POST | `/rest/req_mortgage_loan` | JSON |
| `RequestHousingRefundBalance` | POST | `/rest/req_housing_refund_balance` | JSON |
| `RequestHousingPensionBalance` | POST | `/rest/req_housing_pension_balance` | JSON |
| `RequestHousingLoanStage` | POST | `/rest/req_housing_loan_stage` | JSON |
| `RequestMortgageApplication` | POST | `/rest/req_mortgage_application` | JSON |
| `RequestParkingFineTarget` | POST | `/rest/req_parking_fine_target` | JSON |
| `RequestConfirmVerify` | POST | `/rest/req_confirm_verify` | JSON |
| `RequestPowerBill` | POST | `/rest/req_power_bill` | JSON |
| `RequestMilitaryServiceCert` | POST | `/rest/req_military_service_cert` | JSON |
| `RequestDriverCareerCert` | POST | `/rest/req_driver_career_cert` | JSON |
| `RequestLocalTaxClearanceCert` | POST | `/rest/req_local_tax_clearance_cert` | JSON |
| `RequestBuildingRegisterCho` | POST | `/rest/req_building_register_cho` | JSON |
| `RequestLandRegister` | POST | `/rest/req_land_register` | JSON |
| `RequestCadastralMap` | POST | `/rest/req_cadastral_map` | JSON |
| `RequestForestMap` | POST | `/rest/req_forest_map` | JSON |
| `RequestTaxReturnPdf` | POST | `/rest/req_tax_return_pdf` | JSON |
| `RequestBusinessSales` | POST | `/rest/req_business_sales` | JSON |
| `RequestBusinessPurchase` | POST | `/rest/req_business_purchase` | JSON |
| `RequestEtaxSalesList` | POST | `/rest/req_etax_sales_list` | JSON |
| `RequestEtaxPurchaseList` | POST | `/rest/req_etax_purchase_list` | JSON |
| `RequestEtaxSalesSummary` | POST | `/rest/req_etax_sales_summary` | JSON |
| `RequestEtaxPurchaseSummary` | POST | `/rest/req_etax_purchase_summary` | JSON |
| `RequestEtaxStats` | POST | `/rest/req_etax_stats` | JSON |
| `RequestEtaxClientList` | POST | `/rest/req_etax_client_list` | JSON |
| `RequestEtaxItemList` | POST | `/rest/req_etax_item_list` | JSON |
| `RequestEtaxIssue` | POST | `/rest/req_etax_issue` | JSON |
| `RequestEtaxAmend` | POST | `/rest/req_etax_amend` | JSON |
| `RequestEtaxStatus` | POST | `/rest/req_etax_status` | JSON |
| `RequestVehicleHistory` | POST | `/rest/req_vehicle_history` | JSON |
| `RequestIncomeBundle` | POST | `/rest/req_income_bundle` | JSON |
| `RequestTaxBundle` | POST | `/rest/req_tax_bundle` | JSON |
| `RequestHousingBundle` | POST | `/rest/req_housing_bundle` | JSON |
| `RequestLicenseBundle` | POST | `/rest/req_license_bundle` | JSON |
| `KrasReportJobsCreate` | POST | `/rest/kras_report_jobs` | JSON |
| `KrasReportJobsStatus` | POST | `/rest/kras_report_jobs/status` | JSON |
| `KrasReportJobsPdf` | POST | `/rest/kras_report_jobs/pdf` | JSON 또는 파일 / JSON or file |
| `IrosMonitorRegister` | POST | `/rest/iros_monitor` | JSON |
| `IrosMonitorStatus` | POST | `/rest/iros_monitor/status` | JSON |
| `IrosMonitorChanged` | POST | `/rest/iros_monitor/changed` | JSON |
| `IrosMonitorList` | POST | `/rest/iros_monitor/list` | JSON |
| `BizSearch` | POST | `/rest/biz_search` | JSON |
| `ReverseIp` | POST | `/rest/reverse_ip` | JSON |
| `IpHistory` | POST | `/rest/ip_history` | JSON |
| `UrlHtml` | POST | `/rest/url_html` | JSON |
| `UrlSimilarity` | POST | `/rest/url_similarity` | JSON |
| `GoogleLensSearch` | POST | `/rest/google_lens_search` | JSON |
| `CrawlYoutube` | POST | `/rest/crawl_youtube` | JSON |
| `UrlToMarkdown` | POST | `/rest/url_to_markdown` | JSON |
| `WebCaptureExtract` | POST | `/rest/web_capture_extract` | JSON |
| `Stt` | POST | `/rest/stt` | JSON |
| `VoiceChange` | POST | `/rest/voice_change` | JSON 또는 파일 / JSON or file |
| `FaceBlur` | POST | `/rest/face_blur` | JSON 또는 파일 / JSON or file |
| `PdfToDocx` | POST | `/rest/pdf_to_docx` | JSON 또는 파일 / JSON or file |
| `PdfToImage` | POST | `/rest/pdf_to_image` | JSON 또는 파일 / JSON or file |
| `PdfMerge` | POST | `/rest/pdf_merge` | JSON 또는 파일 / JSON or file |
| `DocxToPdf` | POST | `/rest/docx_to_pdf` | JSON 또는 파일 / JSON or file |
| `FileConvert` | POST | `/rest/file_convert` | JSON 또는 파일 / JSON or file |
| `HwpToPdf` | POST | `/rest/hwp_to_pdf` | JSON 또는 파일 / JSON or file |
| `FileToMarkdown` | POST | `/rest/file_to_markdown` | JSON |
| `FileConvertFormats` | GET | `/rest/file_convert/formats` | JSON |
| `Base64ToImage` | POST | `/rest/base64_to_image` | JSON 또는 파일 / JSON or file |
| `SetWatermark` | POST | `/rest/set_watermark` | JSON 또는 파일 / JSON or file |
| `GetWatermark` | POST | `/rest/get_watermark` | JSON |
| `DrawWatermarkPdf` | POST | `/rest/draw_watermark_pdf` | JSON 또는 파일 / JSON or file |
| `DrawWatermarkImage` | POST | `/rest/draw_watermark_image` | JSON 또는 파일 / JSON or file |
| `RemoveWatermarkImage` | POST | `/rest/remove_watermark_image` | JSON 또는 파일 / JSON or file |
| `RemoveWatermarkPdf` | POST | `/rest/remove_watermark_pdf` | JSON 또는 파일 / JSON or file |
| `RemoveWatermarkVideo` | POST | `/rest/remove_watermark_video` | JSON 또는 파일 / JSON or file |
| `NsfwDetection` | POST | `/rest/nsfw_detection` | JSON |
| `ImageSimilarity` | POST | `/rest/image_similarity` | JSON |
| `VideoToMp3` | POST | `/rest/video_to_mp3` | JSON 또는 파일 / JSON or file |
| `ExtractVideoThumbnail` | POST | `/rest/extract_video_thumbnail` | JSON 또는 파일 / JSON or file |
| `WordCloud` | POST | `/rest/word_cloud` | JSON 또는 파일 / JSON or file |
| `FaceDetection` | POST | `/rest/face_detection` | JSON |
| `KycVerify` | POST | `/rest/kyc_verify` | JSON |
| `LlmModels` | POST | `/rest/llm/models` | JSON |
| `LlmChat` | POST | `/rest/llm/chat` | JSON |
| `ImageBatchStatus` | GET | `/rest/image-generation/jobs/{job_id}` | JSON |
| `ImageBatchResult` | GET | `/rest/image-generation/jobs/{job_id}/images/{index}` | JSON 또는 파일 / JSON or file |
| `LlmSessions` | POST | `/rest/llm/sessions/create` | JSON |
| `TextPronunciation` | POST | `/rest/llm/text_pronunciation` | JSON |

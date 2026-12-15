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
| `CourtAuctionJob` | GET | `/rest/court_auction_jobs` | JSON |
| `CourtAuctionJobFile` | GET | `/rest/court_auction_jobs` | 파일 / file |
| `BidNotice` | POST | `/rest/bid_notice` | JSON |
| `BidAward` | POST | `/rest/bid_award` | JSON |
| `DartDisclosure` | POST | `/rest/dart_disclosure` | JSON |
| `DartCompany` | POST | `/rest/dart_company` | JSON |
| `DartFinancials` | POST | `/rest/dart_financials` | JSON |
| `RtmsTrade` | POST | `/rest/rtms_trade` | JSON |
| `RtmsRent` | POST | `/rest/rtms_rent` | JSON |
| `RegistryDocVerify` | POST | `/rest/registry_doc_verify` | JSON |
| `CorpFinance` | POST | `/rest/corp_finance` | JSON |
| `BuildingRegister` | POST | `/rest/bldrgst` | JSON |
| `AppReviews` | POST | `/rest/app_reviews` | JSON |
| `VehicleEmission` | POST | `/rest/vehicle_emission` | JSON |
| `ExchangeRate` | POST | `/rest/exchange_rate` | JSON |
| `VehicleRecall` | POST | `/rest/vehicle_recall` | JSON |
| `HipassUnpaid` | POST | `/rest/hipass_unpaid` | JSON |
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
| `RequestVehicleRegisterDoc` | POST | `/rest/req_vehicle_register_doc` | JSON |
| `RequestNpsBundle` | POST | `/rest/req_nps_bundle` | JSON |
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

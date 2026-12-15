[**VkObjectType**](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) — Specify an enumeration to track object handle types

The [VkObjectType](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) enumeration defines values, each of which corresponds to a specific Vulkan handle type. These values **can** be used to associate debug information with a particular type of object through one or more extensions.

```c
// Provided by VK_VERSION_1_0
typedef enum VkObjectType {
    VK_OBJECT_TYPE_UNKNOWN = 0,
    VK_OBJECT_TYPE_INSTANCE = 1,
    VK_OBJECT_TYPE_PHYSICAL_DEVICE = 2,
    VK_OBJECT_TYPE_DEVICE = 3,
    VK_OBJECT_TYPE_QUEUE = 4,
    VK_OBJECT_TYPE_SEMAPHORE = 5,
    VK_OBJECT_TYPE_COMMAND_BUFFER = 6,
    VK_OBJECT_TYPE_FENCE = 7,
    VK_OBJECT_TYPE_DEVICE_MEMORY = 8,
    VK_OBJECT_TYPE_BUFFER = 9,
    VK_OBJECT_TYPE_IMAGE = 10,
    VK_OBJECT_TYPE_EVENT = 11,
    VK_OBJECT_TYPE_QUERY_POOL = 12,
    VK_OBJECT_TYPE_BUFFER_VIEW = 13,
    VK_OBJECT_TYPE_IMAGE_VIEW = 14,
    VK_OBJECT_TYPE_SHADER_MODULE = 15,
    VK_OBJECT_TYPE_PIPELINE_CACHE = 16,
    VK_OBJECT_TYPE_PIPELINE_LAYOUT = 17,
    VK_OBJECT_TYPE_RENDER_PASS = 18,
    VK_OBJECT_TYPE_PIPELINE = 19,
    VK_OBJECT_TYPE_DESCRIPTOR_SET_LAYOUT = 20,
    VK_OBJECT_TYPE_SAMPLER = 21,
    VK_OBJECT_TYPE_DESCRIPTOR_POOL = 22,
    VK_OBJECT_TYPE_DESCRIPTOR_SET = 23,
    VK_OBJECT_TYPE_FRAMEBUFFER = 24,
    VK_OBJECT_TYPE_COMMAND_POOL = 25,
  // Provided by VK_VERSION_1_1
    VK_OBJECT_TYPE_DESCRIPTOR_UPDATE_TEMPLATE = 1000085000,
  // Provided by VK_VERSION_1_1
    VK_OBJECT_TYPE_SAMPLER_YCBCR_CONVERSION = 1000156000,
  // Provided by VK_VERSION_1_3
    VK_OBJECT_TYPE_PRIVATE_DATA_SLOT = 1000295000,
  // Provided by VK_KHR_surface
    VK_OBJECT_TYPE_SURFACE_KHR = 1000000000,
  // Provided by VK_KHR_swapchain
    VK_OBJECT_TYPE_SWAPCHAIN_KHR = 1000001000,
  // Provided by VK_KHR_display
    VK_OBJECT_TYPE_DISPLAY_KHR = 1000002000,
  // Provided by VK_KHR_display
    VK_OBJECT_TYPE_DISPLAY_MODE_KHR = 1000002001,
  // Provided by VK_EXT_debug_report
    VK_OBJECT_TYPE_DEBUG_REPORT_CALLBACK_EXT = 1000011000,
  // Provided by VK_KHR_video_queue
    VK_OBJECT_TYPE_VIDEO_SESSION_KHR = 1000023000,
  // Provided by VK_KHR_video_queue
    VK_OBJECT_TYPE_VIDEO_SESSION_PARAMETERS_KHR = 1000023001,
  // Provided by VK_NVX_binary_import
    VK_OBJECT_TYPE_CU_MODULE_NVX = 1000029000,
  // Provided by VK_NVX_binary_import
    VK_OBJECT_TYPE_CU_FUNCTION_NVX = 1000029001,
  // Provided by VK_EXT_debug_utils
    VK_OBJECT_TYPE_DEBUG_UTILS_MESSENGER_EXT = 1000128000,
  // Provided by VK_AMD_gpa_interface
    VK_OBJECT_TYPE_GPA_SESSION_AMD = 1000133000,
  // Provided by VK_KHR_acceleration_structure
    VK_OBJECT_TYPE_ACCELERATION_STRUCTURE_KHR = 1000150000,
  // Provided by VK_EXT_validation_cache
    VK_OBJECT_TYPE_VALIDATION_CACHE_EXT = 1000160000,
  // Provided by VK_NV_ray_tracing
    VK_OBJECT_TYPE_ACCELERATION_STRUCTURE_NV = 1000165000,
  // Provided by VK_INTEL_performance_query
    VK_OBJECT_TYPE_PERFORMANCE_CONFIGURATION_INTEL = 1000210000,
  // Provided by VK_KHR_deferred_host_operations
    VK_OBJECT_TYPE_DEFERRED_OPERATION_KHR = 1000268000,
  // Provided by VK_NV_device_generated_commands
    VK_OBJECT_TYPE_INDIRECT_COMMANDS_LAYOUT_NV = 1000277000,
#ifdef VK_ENABLE_BETA_EXTENSIONS
  // Provided by VK_NV_cuda_kernel_launch
    VK_OBJECT_TYPE_CUDA_MODULE_NV = 1000307000,
#endif
#ifdef VK_ENABLE_BETA_EXTENSIONS
  // Provided by VK_NV_cuda_kernel_launch
    VK_OBJECT_TYPE_CUDA_FUNCTION_NV = 1000307001,
#endif
  // Provided by VK_FUCHSIA_buffer_collection
    VK_OBJECT_TYPE_BUFFER_COLLECTION_FUCHSIA = 1000366000,
  // Provided by VK_EXT_opacity_micromap
    VK_OBJECT_TYPE_MICROMAP_EXT = 1000396000,
  // Provided by VK_ARM_tensors
    VK_OBJECT_TYPE_TENSOR_ARM = 1000460000,
  // Provided by VK_ARM_tensors
    VK_OBJECT_TYPE_TENSOR_VIEW_ARM = 1000460001,
  // Provided by VK_NV_optical_flow
    VK_OBJECT_TYPE_OPTICAL_FLOW_SESSION_NV = 1000464000,
  // Provided by VK_EXT_shader_object
    VK_OBJECT_TYPE_SHADER_EXT = 1000482000,
  // Provided by VK_KHR_pipeline_binary
    VK_OBJECT_TYPE_PIPELINE_BINARY_KHR = 1000483000,
  // Provided by VK_ARM_data_graph
    VK_OBJECT_TYPE_DATA_GRAPH_PIPELINE_SESSION_ARM = 1000507000,
  // Provided by VK_NV_external_compute_queue
    VK_OBJECT_TYPE_EXTERNAL_COMPUTE_QUEUE_NV = 1000556000,
  // Provided by VK_EXT_device_generated_commands
    VK_OBJECT_TYPE_INDIRECT_COMMANDS_LAYOUT_EXT = 1000572000,
  // Provided by VK_EXT_device_generated_commands
    VK_OBJECT_TYPE_INDIRECT_EXECUTION_SET_EXT = 1000572001,
  // Provided by VK_ARM_shader_instrumentation
    VK_OBJECT_TYPE_SHADER_INSTRUMENTATION_ARM = 1000607000,
  // Provided by VK_KHR_descriptor_update_template
    VK_OBJECT_TYPE_DESCRIPTOR_UPDATE_TEMPLATE_KHR = VK_OBJECT_TYPE_DESCRIPTOR_UPDATE_TEMPLATE,
  // Provided by VK_KHR_sampler_ycbcr_conversion
    VK_OBJECT_TYPE_SAMPLER_YCBCR_CONVERSION_KHR = VK_OBJECT_TYPE_SAMPLER_YCBCR_CONVERSION,
  // Provided by VK_EXT_private_data
    VK_OBJECT_TYPE_PRIVATE_DATA_SLOT_EXT = VK_OBJECT_TYPE_PRIVATE_DATA_SLOT,
} VkObjectType;
```

## Description

| [VkObjectType](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | Vulkan Handle Type |
|---|---|
| [VK\_OBJECT\_TYPE\_UNKNOWN](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | Unknown/Undefined Handle |
| [VK\_OBJECT\_TYPE\_INSTANCE](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkInstance](https://docs.vulkan.org/refpages/latest/refpages/source/VkInstance.html) |
| [VK\_OBJECT\_TYPE\_PHYSICAL\_DEVICE](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html) |
| [VK\_OBJECT\_TYPE\_DEVICE](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) |
| [VK\_OBJECT\_TYPE\_QUEUE](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkQueue](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueue.html) |
| [VK\_OBJECT\_TYPE\_SEMAPHORE](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkSemaphore](https://docs.vulkan.org/refpages/latest/refpages/source/VkSemaphore.html) |
| [VK\_OBJECT\_TYPE\_COMMAND\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkCommandBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandBuffer.html) |
| [VK\_OBJECT\_TYPE\_FENCE](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkFence](https://docs.vulkan.org/refpages/latest/refpages/source/VkFence.html) |
| [VK\_OBJECT\_TYPE\_DEVICE\_MEMORY](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkDeviceMemory](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemory.html) |
| [VK\_OBJECT\_TYPE\_BUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkBuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkBuffer.html) |
| [VK\_OBJECT\_TYPE\_IMAGE](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkImage](https://docs.vulkan.org/refpages/latest/refpages/source/VkImage.html) |
| [VK\_OBJECT\_TYPE\_EVENT](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkEvent](https://docs.vulkan.org/refpages/latest/refpages/source/VkEvent.html) |
| [VK\_OBJECT\_TYPE\_QUERY\_POOL](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkQueryPool](https://docs.vulkan.org/refpages/latest/refpages/source/VkQueryPool.html) |
| [VK\_OBJECT\_TYPE\_BUFFER\_VIEW](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkBufferView](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferView.html) |
| [VK\_OBJECT\_TYPE\_IMAGE\_VIEW](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkImageView](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageView.html) |
| [VK\_OBJECT\_TYPE\_SHADER\_MODULE](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkShaderModule](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderModule.html) |
| [VK\_OBJECT\_TYPE\_PIPELINE\_CACHE](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkPipelineCache](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCache.html) |
| [VK\_OBJECT\_TYPE\_PIPELINE\_LAYOUT](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkPipelineLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineLayout.html) |
| [VK\_OBJECT\_TYPE\_RENDER\_PASS](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkRenderPass](https://docs.vulkan.org/refpages/latest/refpages/source/VkRenderPass.html) |
| [VK\_OBJECT\_TYPE\_PIPELINE](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipeline.html) |
| [VK\_OBJECT\_TYPE\_DESCRIPTOR\_SET\_LAYOUT](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkDescriptorSetLayout](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayout.html) |
| [VK\_OBJECT\_TYPE\_SAMPLER](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkSampler](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampler.html) |
| [VK\_OBJECT\_TYPE\_DESCRIPTOR\_POOL](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkDescriptorPool](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorPool.html) |
| [VK\_OBJECT\_TYPE\_DESCRIPTOR\_SET](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkDescriptorSet](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSet.html) |
| [VK\_OBJECT\_TYPE\_FRAMEBUFFER](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkFramebuffer](https://docs.vulkan.org/refpages/latest/refpages/source/VkFramebuffer.html) |
| [VK\_OBJECT\_TYPE\_COMMAND\_POOL](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkCommandPool](https://docs.vulkan.org/refpages/latest/refpages/source/VkCommandPool.html) |
| [VK\_OBJECT\_TYPE\_SAMPLER\_YCBCR\_CONVERSION](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkSamplerYcbcrConversion](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerYcbcrConversion.html) |
| [VK\_OBJECT\_TYPE\_DESCRIPTOR\_UPDATE\_TEMPLATE](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkDescriptorUpdateTemplate](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorUpdateTemplate.html) |
| [VK\_OBJECT\_TYPE\_PRIVATE\_DATA\_SLOT](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkPrivateDataSlot](https://docs.vulkan.org/refpages/latest/refpages/source/VkPrivateDataSlot.html) |
| [VK\_OBJECT\_TYPE\_SURFACE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSurfaceKHR.html) |
| [VK\_OBJECT\_TYPE\_SWAPCHAIN\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkSwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainKHR.html) |
| [VK\_OBJECT\_TYPE\_DISPLAY\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkDisplayKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayKHR.html) |
| [VK\_OBJECT\_TYPE\_DISPLAY\_MODE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkDisplayModeKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDisplayModeKHR.html) |
| [VK\_OBJECT\_TYPE\_DEBUG\_REPORT\_CALLBACK\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkDebugReportCallbackEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugReportCallbackEXT.html) |
| [VK\_OBJECT\_TYPE\_VIDEO\_SESSION\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkVideoSessionKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionKHR.html) |
| [VK\_OBJECT\_TYPE\_VIDEO\_SESSION\_PARAMETERS\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkVideoSessionParametersKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkVideoSessionParametersKHR.html) |
| [VK\_OBJECT\_TYPE\_CU\_MODULE\_NVX](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkCuModuleNVX](https://docs.vulkan.org/refpages/latest/refpages/source/VkCuModuleNVX.html) |
| [VK\_OBJECT\_TYPE\_CU\_FUNCTION\_NVX](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkCuFunctionNVX](https://docs.vulkan.org/refpages/latest/refpages/source/VkCuFunctionNVX.html) |
| [VK\_OBJECT\_TYPE\_DEBUG\_UTILS\_MESSENGER\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkDebugUtilsMessengerEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsMessengerEXT.html) |
| [VK\_OBJECT\_TYPE\_GPA\_SESSION\_AMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkGpaSessionAMD](https://docs.vulkan.org/refpages/latest/refpages/source/VkGpaSessionAMD.html) |
| [VK\_OBJECT\_TYPE\_ACCELERATION\_STRUCTURE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkAccelerationStructureKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureKHR.html) |
| [VK\_OBJECT\_TYPE\_VALIDATION\_CACHE\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkValidationCacheEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkValidationCacheEXT.html) |
| [VK\_OBJECT\_TYPE\_ACCELERATION\_STRUCTURE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkAccelerationStructureNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureNV.html) |
| [VK\_OBJECT\_TYPE\_PERFORMANCE\_CONFIGURATION\_INTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkPerformanceConfigurationINTEL](https://docs.vulkan.org/refpages/latest/refpages/source/VkPerformanceConfigurationINTEL.html) |
| [VK\_OBJECT\_TYPE\_DEFERRED\_OPERATION\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkDeferredOperationKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeferredOperationKHR.html) |
| [VK\_OBJECT\_TYPE\_INDIRECT\_COMMANDS\_LAYOUT\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkIndirectCommandsLayoutNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutNV.html) |
| [VK\_OBJECT\_TYPE\_CUDA\_MODULE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkCudaModuleNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCudaModuleNV.html) |
| [VK\_OBJECT\_TYPE\_CUDA\_FUNCTION\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkCudaFunctionNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkCudaFunctionNV.html) |
| [VK\_OBJECT\_TYPE\_INDIRECT\_COMMANDS\_LAYOUT\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkIndirectCommandsLayoutEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectCommandsLayoutEXT.html) |
| [VK\_OBJECT\_TYPE\_INDIRECT\_EXECUTION\_SET\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkIndirectExecutionSetEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkIndirectExecutionSetEXT.html) |
| [VK\_OBJECT\_TYPE\_BUFFER\_COLLECTION\_FUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkBufferCollectionFUCHSIA](https://docs.vulkan.org/refpages/latest/refpages/source/VkBufferCollectionFUCHSIA.html) |
| [VK\_OBJECT\_TYPE\_MICROMAP\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapEXT.html) |
| [VK\_OBJECT\_TYPE\_OPTICAL\_FLOW\_SESSION\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkOpticalFlowSessionNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkOpticalFlowSessionNV.html) |
| [VK\_OBJECT\_TYPE\_SHADER\_EXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkShaderEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderEXT.html) |
| [VK\_OBJECT\_TYPE\_PIPELINE\_BINARY\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkPipelineBinaryKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryKHR.html) |
| [VK\_OBJECT\_TYPE\_TENSOR\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkTensorARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorARM.html) |
| [VK\_OBJECT\_TYPE\_TENSOR\_VIEW\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkTensorViewARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorViewARM.html) |
| [VK\_OBJECT\_TYPE\_DATA\_GRAPH\_PIPELINE\_SESSION\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkDataGraphPipelineSessionARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDataGraphPipelineSessionARM.html) |
| [VK\_OBJECT\_TYPE\_EXTERNAL\_COMPUTE\_QUEUE\_NV](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkExternalComputeQueueNV](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalComputeQueueNV.html) |
| [VK\_OBJECT\_TYPE\_SHADER\_INSTRUMENTATION\_ARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkObjectType.html) | [VkShaderInstrumentationARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkShaderInstrumentationARM.html) |

Table 1. `VkObjectType` and Vulkan Handle Relationship

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDebugUtilsObjectNameInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsObjectNameInfoEXT.html), [VkDebugUtilsObjectTagInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDebugUtilsObjectTagInfoEXT.html), [VkDeviceMemoryReportCallbackDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceMemoryReportCallbackDataEXT.html), [vkGetPrivateData](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPrivateData.html), [vkGetPrivateData](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPrivateData.html), [vkSetPrivateData](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetPrivateData.html), [vkSetPrivateData](https://docs.vulkan.org/refpages/latest/refpages/source/vkSetPrivateData.html)

[**VkPipelineBinaryKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryKHR.html) — Opaque handle to a pipeline binary object

Pipeline binary objects allow the result of pipeline construction to be reused between pipelines and between runs of an application. Reuse is achieved by extracting pipeline binaries from a [VkPipeline](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipeline.html) object, associating them with a corresponding [VkPipelineBinaryKeyKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryKeyKHR.html) and then adding a [VkPipelineBinaryInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryInfoKHR.html) to the `pNext` chain of any `Vk*PipelineCreateInfo` when creating a pipeline. Pipeline binaries can be reused between runs by extracting `VkPipelineBinaryDataKHR` from `VkPipelineBinaryKHR` objects, saving the contents, and then using them to create a `VkPipelineBinaryKHR` object on subsequent runs.

When creating a pipeline that includes [VkPipelineBinaryInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryInfoKHR.html) in the `pNext` chain, or has the [VK\_PIPELINE\_CREATE\_2\_CAPTURE\_DATA\_BIT\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCreateFlagBits2KHR.html) flag set, the use of [VkPipelineCache](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineCache.html) objects is not allowed.

Pipeline binary objects are represented by `VkPipelineBinaryKHR` handles:

```c
// Provided by VK_KHR_pipeline_binary
VK_DEFINE_NON_DISPATCHABLE_HANDLE(VkPipelineBinaryKHR)
```

## See Also

[VK\_DEFINE\_NON\_DISPATCHABLE\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_DEFINE_NON_DISPATCHABLE_HANDLE.html), [VK\_KHR\_pipeline\_binary](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_pipeline_binary.html), [VkPipelineBinaryDataInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryDataInfoKHR.html), [VkPipelineBinaryHandlesInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryHandlesInfoKHR.html), [VkPipelineBinaryInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPipelineBinaryInfoKHR.html), [vkDestroyPipelineBinaryKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyPipelineBinaryKHR.html)

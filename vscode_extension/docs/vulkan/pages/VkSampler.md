[**VkSampler**](https://docs.vulkan.org/refpages/latest/refpages/source/VkSampler.html) — Opaque handle to a sampler object

`VkSampler` objects represent the state of an image sampler which is used by the implementation to read image data and apply filtering and other transformations for the shader.

Samplers are represented by `VkSampler` handles:

```c
// Provided by VK_VERSION_1_0
VK_DEFINE_NON_DISPATCHABLE_HANDLE(VkSampler)
```

## See Also

[VK\_DEFINE\_NON\_DISPATCHABLE\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_DEFINE_NON_DISPATCHABLE_HANDLE.html), [VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkDescriptorDataEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorDataEXT.html), [VkDescriptorImageInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorImageInfo.html), [VkDescriptorSetLayoutBinding](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorSetLayoutBinding.html), [VkImageViewHandleInfoNVX](https://docs.vulkan.org/refpages/latest/refpages/source/VkImageViewHandleInfoNVX.html), [VkSamplerCaptureDescriptorDataInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkSamplerCaptureDescriptorDataInfoEXT.html), [vkCreateSampler](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateSampler.html), [vkDestroySampler](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroySampler.html)

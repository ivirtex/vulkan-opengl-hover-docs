[**VkTensorViewARM**](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorViewARM.html) — Opaque handle to an tensor view object

Tensor objects are not directly accessed by pipelines for reading or writing tensor data. Instead, *tensor views* representing the tensor subresources and containing additional metadata are used for that purpose. Views **must** be created on tensors of compatible types.

Tensor views are represented by `VkTensorViewARM` handles:

```c
// Provided by VK_ARM_tensors
VK_DEFINE_NON_DISPATCHABLE_HANDLE(VkTensorViewARM)
```

## See Also

[VK\_ARM\_tensors](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html), [VK\_DEFINE\_NON\_DISPATCHABLE\_HANDLE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_DEFINE_NON_DISPATCHABLE_HANDLE.html), [VkDescriptorGetTensorInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkDescriptorGetTensorInfoARM.html), [VkTensorViewCaptureDescriptorDataInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkTensorViewCaptureDescriptorDataInfoARM.html), [VkWriteDescriptorSetTensorARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkWriteDescriptorSetTensorARM.html), [vkCreateTensorViewARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateTensorViewARM.html), [vkDestroyTensorViewARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkDestroyTensorViewARM.html)

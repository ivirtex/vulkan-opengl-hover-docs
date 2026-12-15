[**vkGetPhysicalDeviceExternalTensorPropertiesARM**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceExternalTensorPropertiesARM.html) — Function for querying external tensor handle capabilities.

To query the external handle types supported by tensors, call:

```c
// Provided by VK_ARM_tensors
void vkGetPhysicalDeviceExternalTensorPropertiesARM(
    VkPhysicalDevice physicalDevice,
    const VkPhysicalDeviceExternalTensorInfoARM* pExternalTensorInfo,
    VkExternalTensorPropertiesARM* pExternalTensorProperties);
```

## Parameters

- `physicalDevice` is the physical device from which to query the tensor capabilities.
- `pExternalTensorInfo` is a pointer to a [VkPhysicalDeviceExternalTensorInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceExternalTensorInfoARM.html) structure describing the parameters that would be consumed by [vkCreateTensorARM](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateTensorARM.html).
- `pExternalTensorProperties` is a pointer to a [VkExternalTensorPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalTensorPropertiesARM.html) structure in which the capabilities are returned.

## See Also

[VK\_ARM\_tensors](https://docs.vulkan.org/refpages/latest/refpages/source/VK_ARM_tensors.html), [VkExternalTensorPropertiesARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkExternalTensorPropertiesARM.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html), [VkPhysicalDeviceExternalTensorInfoARM](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceExternalTensorInfoARM.html)

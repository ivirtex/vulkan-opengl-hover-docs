[**vkGetPhysicalDeviceFeatures**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures.html) — Reports capabilities of a physical device

To query supported features, call:

> This functionality is superseded by [vkGetPhysicalDeviceFeatures2](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#vkGetPhysicalDeviceFeatures2). See [Legacy Functionality](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#legacy-gpdp2) for more information.

```c
// Provided by VK_VERSION_1_0
void vkGetPhysicalDeviceFeatures(
    VkPhysicalDevice                            physicalDevice,
    VkPhysicalDeviceFeatures*                   pFeatures);
```

## Parameters

- `physicalDevice` is the physical device from which to query the supported features.
- `pFeatures` is a pointer to a [VkPhysicalDeviceFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures.html) structure in which the physical device features are returned. For each feature, a value of [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) specifies that the feature is supported on this physical device, and [VK\_FALSE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_FALSE.html) specifies that the feature is not supported.

## See Also

[VK\_VERSION\_1\_0](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_0.html), [VkPhysicalDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevice.html), [VkPhysicalDeviceFeatures](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures.html)

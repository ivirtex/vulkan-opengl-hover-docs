[**vkGetDeviceMicromapCompatibilityEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceMicromapCompatibilityEXT.html) — Check if a serialized micromap is compatible with the current device

To check if a serialized [VkMicromapEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapEXT.html) is compatible with the current device call:

```c
// Provided by VK_EXT_opacity_micromap
void vkGetDeviceMicromapCompatibilityEXT(
    VkDevice device,
    const VkMicromapVersionInfoEXT* pVersionInfo,
    VkAccelerationStructureCompatibilityKHR* pCompatibility);
```

## Parameters

- `device` is the device to check the version against.
- `pVersionInfo` is a pointer to a [VkMicromapVersionInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapVersionInfoEXT.html) structure specifying version information to check against the device.
- `pCompatibility` is a pointer to a [VkAccelerationStructureCompatibilityKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCompatibilityKHR.html) value in which compatibility information is returned.

### Valid Usage

- The [`VkPhysicalDeviceOpacityMicromapFeaturesEXT`::`micromap`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-micromapEXT) feature **must** be enabled

## See Also

[VK\_EXT\_opacity\_micromap](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_opacity_micromap.html), [VkAccelerationStructureCompatibilityKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCompatibilityKHR.html), [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html), [VkMicromapVersionInfoEXT](https://docs.vulkan.org/refpages/latest/refpages/source/VkMicromapVersionInfoEXT.html)

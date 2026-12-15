[**VkAccelerationStructureCompatibilityKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCompatibilityKHR.html) — Acceleration structure compatibility

Possible values of `pCompatibility` returned by [vkGetDeviceAccelerationStructureCompatibilityKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceAccelerationStructureCompatibilityKHR.html) are:

```c
// Provided by VK_KHR_acceleration_structure
typedef enum VkAccelerationStructureCompatibilityKHR {
    VK_ACCELERATION_STRUCTURE_COMPATIBILITY_COMPATIBLE_KHR = 0,
    VK_ACCELERATION_STRUCTURE_COMPATIBILITY_INCOMPATIBLE_KHR = 1,
} VkAccelerationStructureCompatibilityKHR;
```

## Description

- [VK\_ACCELERATION\_STRUCTURE\_COMPATIBILITY\_COMPATIBLE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCompatibilityKHR.html) if the `pVersionData` version acceleration structure is compatible with `device`.
- [VK\_ACCELERATION\_STRUCTURE\_COMPATIBILITY\_INCOMPATIBLE\_KHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAccelerationStructureCompatibilityKHR.html) if the `pVersionData` version acceleration structure is not compatible with `device`.

## See Also

[VK\_KHR\_acceleration\_structure](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_acceleration_structure.html), [vkGetDeviceAccelerationStructureCompatibilityKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceAccelerationStructureCompatibilityKHR.html), [vkGetDeviceMicromapCompatibilityEXT](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetDeviceMicromapCompatibilityEXT.html)

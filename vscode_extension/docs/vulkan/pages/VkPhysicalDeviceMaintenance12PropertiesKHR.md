[**VkPhysicalDeviceMaintenance12PropertiesKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceMaintenance12PropertiesKHR.html) — Structure describing various implementation-defined properties introduced with VK_KHR_maintenance12

The `VkPhysicalDeviceMaintenance12PropertiesKHR` structure is defined as:

```c
// Provided by VK_KHR_maintenance12
typedef struct VkPhysicalDeviceMaintenance12PropertiesKHR {
    VkStructureType sType;
    void* pNext;
    uint32_t maxInputAttachmentIndex;
} VkPhysicalDeviceMaintenance12PropertiesKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `maxInputAttachmentIndex` is the maximum input attachment index when the [`maintenance12`](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#features-maintenance12) feature is enabled.

## Description

If the `VkPhysicalDeviceMaintenance12PropertiesKHR` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

## See Also

[VK\_KHR\_maintenance12](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance12.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

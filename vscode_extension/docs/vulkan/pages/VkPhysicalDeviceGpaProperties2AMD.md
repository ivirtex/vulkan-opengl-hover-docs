[**VkPhysicalDeviceGpaProperties2AMD**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceGpaProperties2AMD.html) — Structure describing additional GPU performance API properties for a physical device

The `VkPhysicalDeviceGpaProperties2AMD` structure is defined as:

```c
// Provided by VK_AMD_gpa_interface
typedef struct VkPhysicalDeviceGpaProperties2AMD {
    VkStructureType sType;
    void* pNext;
    uint32_t revisionId;
} VkPhysicalDeviceGpaProperties2AMD;
```

## Members

The members of the `VkPhysicalDeviceGpaProperties2AMD` structure describe the following:

## Description

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `revisionId` is the GPU product identifier that may be used to classify its GPA behavior.

If the `VkPhysicalDeviceGpaProperties2AMD` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

## See Also

[VK\_AMD\_gpa\_interface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_AMD_gpa_interface.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

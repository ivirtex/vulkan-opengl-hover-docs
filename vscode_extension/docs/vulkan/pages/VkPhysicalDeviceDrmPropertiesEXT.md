[**VkPhysicalDeviceDrmPropertiesEXT**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDrmPropertiesEXT.html) — Structure containing DRM information of a physical device

The `VkPhysicalDeviceDrmPropertiesEXT` structure is defined as:

```c
// Provided by VK_EXT_physical_device_drm
typedef struct VkPhysicalDeviceDrmPropertiesEXT {
    VkStructureType sType;
    void* pNext;
    VkBool32 hasPrimary;
    VkBool32 hasRender;
    int64_t primaryMajor;
    int64_t primaryMinor;
    int64_t renderMajor;
    int64_t renderMinor;
} VkPhysicalDeviceDrmPropertiesEXT;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `hasPrimary` is a boolean indicating whether the physical device has a DRM primary node.
- `hasRender` is a boolean indicating whether the physical device has a DRM render node.
- `primaryMajor` is the DRM primary node major number, if any.
- `primaryMinor` is the DRM primary node minor number, if any.
- `renderMajor` is the DRM render node major number, if any.
- `renderMinor` is the DRM render node minor number, if any.

## Description

If the `VkPhysicalDeviceDrmPropertiesEXT` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

These are properties of the DRM information of a physical device.

## See Also

[VK\_EXT\_physical\_device\_drm](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_physical_device_drm.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

[**VkIOSSurfaceCreateInfoMVK**](https://docs.vulkan.org/refpages/latest/refpages/source/VkIOSSurfaceCreateInfoMVK.html) — Structure specifying parameters of a newly created iOS surface object

The [VkIOSSurfaceCreateInfoMVK](https://docs.vulkan.org/refpages/latest/refpages/source/VkIOSSurfaceCreateInfoMVK.html) structure is defined as:

```c
// Provided by VK_MVK_ios_surface
typedef struct VkIOSSurfaceCreateInfoMVK {
    VkStructureType sType;
    const void* pNext;
    VkIOSSurfaceCreateFlagsMVK flags;
    const void* pView;
} VkIOSSurfaceCreateInfoMVK;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is reserved for future use.
- `pView` is a reference to either a [CAMetalLayer](https://docs.vulkan.org/refpages/latest/refpages/source/CAMetalLayer.html) object or a `UIView` object.

### Valid Usage

- If `pView` is a [CAMetalLayer](https://docs.vulkan.org/refpages/latest/refpages/source/CAMetalLayer.html) object, it **must** be a valid [CAMetalLayer](https://docs.vulkan.org/refpages/latest/refpages/source/CAMetalLayer.html)
- If `pView` is a `UIView` object, it **must** be a valid `UIView`, **must** be backed by a `CALayer` object of type [CAMetalLayer](https://docs.vulkan.org/refpages/latest/refpages/source/CAMetalLayer.html), and [vkCreateIOSSurfaceMVK](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateIOSSurfaceMVK.html) **must** be called on the main thread

## See Also

[VK\_MVK\_ios\_surface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MVK_ios_surface.html), [VkIOSSurfaceCreateFlagsMVK](https://docs.vulkan.org/refpages/latest/refpages/source/VkIOSSurfaceCreateFlagsMVK.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreateIOSSurfaceMVK](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateIOSSurfaceMVK.html)

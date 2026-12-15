[**VkMacOSSurfaceCreateInfoMVK**](https://docs.vulkan.org/refpages/latest/refpages/source/VkMacOSSurfaceCreateInfoMVK.html) — Structure specifying parameters of a newly created macOS surface object

The [VkMacOSSurfaceCreateInfoMVK](https://docs.vulkan.org/refpages/latest/refpages/source/VkMacOSSurfaceCreateInfoMVK.html) structure is defined as:

```c
// Provided by VK_MVK_macos_surface
typedef struct VkMacOSSurfaceCreateInfoMVK {
    VkStructureType sType;
    const void* pNext;
    VkMacOSSurfaceCreateFlagsMVK flags;
    const void* pView;
} VkMacOSSurfaceCreateInfoMVK;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is reserved for future use.
- `pView` is a reference to either a [CAMetalLayer](https://docs.vulkan.org/refpages/latest/refpages/source/CAMetalLayer.html) object or an `NSView` object.

### Valid Usage

- If `pView` is a [CAMetalLayer](https://docs.vulkan.org/refpages/latest/refpages/source/CAMetalLayer.html) object, it **must** be a valid [CAMetalLayer](https://docs.vulkan.org/refpages/latest/refpages/source/CAMetalLayer.html)
- If `pView` is an `NSView` object, it **must** be a valid `NSView`, **must** be backed by a `CALayer` object of type [CAMetalLayer](https://docs.vulkan.org/refpages/latest/refpages/source/CAMetalLayer.html), and [vkCreateMacOSSurfaceMVK](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateMacOSSurfaceMVK.html) **must** be called on the main thread

## See Also

[VK\_MVK\_macos\_surface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_MVK_macos_surface.html), [VkMacOSSurfaceCreateFlagsMVK](https://docs.vulkan.org/refpages/latest/refpages/source/VkMacOSSurfaceCreateFlagsMVK.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreateMacOSSurfaceMVK](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateMacOSSurfaceMVK.html)

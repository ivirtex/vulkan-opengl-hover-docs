[**VkAndroidSurfaceCreateInfoKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkAndroidSurfaceCreateInfoKHR.html) — Structure specifying parameters of a newly created Android surface object

The `VkAndroidSurfaceCreateInfoKHR` structure is defined as:

```c
// Provided by VK_KHR_android_surface
typedef struct VkAndroidSurfaceCreateInfoKHR {
    VkStructureType sType;
    const void* pNext;
    VkAndroidSurfaceCreateFlagsKHR flags;
    struct ANativeWindow* window;
} VkAndroidSurfaceCreateInfoKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.
- `flags` is reserved for future use.
- `window` is a pointer to the [ANativeWindow](https://docs.vulkan.org/refpages/latest/refpages/source/ANativeWindow.html) to associate the surface with.

### Valid Usage

- `window` **must** point to a valid Android [ANativeWindow](https://docs.vulkan.org/refpages/latest/refpages/source/ANativeWindow.html)

## See Also

[VK\_KHR\_android\_surface](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_android_surface.html), [VkAndroidSurfaceCreateFlagsKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkAndroidSurfaceCreateFlagsKHR.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html), [vkCreateAndroidSurfaceKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateAndroidSurfaceKHR.html)

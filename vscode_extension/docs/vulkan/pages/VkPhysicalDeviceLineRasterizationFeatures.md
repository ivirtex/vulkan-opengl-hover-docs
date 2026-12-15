[**VkPhysicalDeviceLineRasterizationFeatures**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceLineRasterizationFeatures.html) — Structure describing the line rasterization features that can be supported by an implementation

The `VkPhysicalDeviceLineRasterizationFeatures` structure is defined as:

```c
// Provided by VK_VERSION_1_4
typedef struct VkPhysicalDeviceLineRasterizationFeatures {
    VkStructureType sType;
    void* pNext;
    VkBool32 rectangularLines;
    VkBool32 bresenhamLines;
    VkBool32 smoothLines;
    VkBool32 stippledRectangularLines;
    VkBool32 stippledBresenhamLines;
    VkBool32 stippledSmoothLines;
} VkPhysicalDeviceLineRasterizationFeatures;
```

```c
// Provided by VK_KHR_line_rasterization
// Equivalent to VkPhysicalDeviceLineRasterizationFeatures
typedef VkPhysicalDeviceLineRasterizationFeatures VkPhysicalDeviceLineRasterizationFeaturesKHR;
```

```c
// Provided by VK_EXT_line_rasterization
// Equivalent to VkPhysicalDeviceLineRasterizationFeatures
typedef VkPhysicalDeviceLineRasterizationFeatures VkPhysicalDeviceLineRasterizationFeaturesEXT;
```

## Members

This structure describes the following features:

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.

## Description

- `rectangularLines` indicates whether the implementation supports [rectangular line rasterization](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-lines).
- `bresenhamLines` indicates whether the implementation supports [Bresenham-style line rasterization](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-lines-bresenham).
- `smoothLines` indicates whether the implementation supports [smooth line rasterization](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-lines-smooth).
- `stippledRectangularLines` indicates whether the implementation supports [stippled line rasterization](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-lines-stipple) with [VK\_LINE\_RASTERIZATION\_MODE\_RECTANGULAR](https://docs.vulkan.org/refpages/latest/refpages/source/VkLineRasterizationModeEXT.html) lines.
- `stippledBresenhamLines` indicates whether the implementation supports [stippled line rasterization](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-lines-stipple) with [VK\_LINE\_RASTERIZATION\_MODE\_BRESENHAM](https://docs.vulkan.org/refpages/latest/refpages/source/VkLineRasterizationModeEXT.html) lines.
- `stippledSmoothLines` indicates whether the implementation supports [stippled line rasterization](https://registry.khronos.org/vulkan/specs/latest/html/vkspec.html#primsrast-lines-stipple) with [VK\_LINE\_RASTERIZATION\_MODE\_RECTANGULAR\_SMOOTH](https://docs.vulkan.org/refpages/latest/refpages/source/VkLineRasterizationModeEXT.html) lines.

If the `VkPhysicalDeviceLineRasterizationFeatures` structure is included in the `pNext` chain of the [VkPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceFeatures2.html) structure passed to [vkGetPhysicalDeviceFeatures2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceFeatures2.html), it is filled in to indicate whether each corresponding feature is supported. If the application wishes to use a [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html) with any features described by `VkPhysicalDeviceLineRasterizationFeatures`, it **must** add an instance of the structure, with the desired feature members set to [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html), to the `pNext` chain of [VkDeviceCreateInfo](https://docs.vulkan.org/refpages/latest/refpages/source/VkDeviceCreateInfo.html) when creating the [VkDevice](https://docs.vulkan.org/refpages/latest/refpages/source/VkDevice.html).

## See Also

[VK\_EXT\_line\_rasterization](https://docs.vulkan.org/refpages/latest/refpages/source/VK_EXT_line_rasterization.html), [VK\_KHR\_line\_rasterization](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_line_rasterization.html), [VK\_VERSION\_1\_4](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_4.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

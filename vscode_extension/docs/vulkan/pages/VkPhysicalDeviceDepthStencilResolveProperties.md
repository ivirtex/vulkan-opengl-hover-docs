[**VkPhysicalDeviceDepthStencilResolveProperties**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceDepthStencilResolveProperties.html) — Structure describing depth/stencil resolve properties that can be supported by an implementation

The `VkPhysicalDeviceDepthStencilResolveProperties` structure is defined as:

```c
// Provided by VK_VERSION_1_2
typedef struct VkPhysicalDeviceDepthStencilResolveProperties {
    VkStructureType sType;
    void* pNext;
    VkResolveModeFlags supportedDepthResolveModes;
    VkResolveModeFlags supportedStencilResolveModes;
    VkBool32 independentResolveNone;
    VkBool32 independentResolve;
} VkPhysicalDeviceDepthStencilResolveProperties;
```

```c
// Provided by VK_KHR_depth_stencil_resolve
// Equivalent to VkPhysicalDeviceDepthStencilResolveProperties
typedef VkPhysicalDeviceDepthStencilResolveProperties VkPhysicalDeviceDepthStencilResolvePropertiesKHR;
```

## Members

- `sType` is a [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html) value identifying this structure.
- `pNext` is `NULL` or a pointer to a structure extending this structure.

## Description

- `supportedDepthResolveModes` is a bitmask of [VkResolveModeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBits.html) indicating the set of supported depth resolve modes. [VK\_RESOLVE\_MODE\_SAMPLE\_ZERO\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBitsKHR.html) **must** be included in the set but implementations **may** support additional modes.
- `supportedStencilResolveModes` is a bitmask of [VkResolveModeFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBits.html) indicating the set of supported stencil resolve modes. [VK\_RESOLVE\_MODE\_SAMPLE\_ZERO\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBitsKHR.html) **must** be included in the set but implementations **may** support additional modes. [VK\_RESOLVE\_MODE\_AVERAGE\_BIT](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBitsKHR.html) **must** not be included in the set.
- `independentResolveNone` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) if the implementation supports setting the depth and stencil resolve modes to different values when one of those modes is [VK\_RESOLVE\_MODE\_NONE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBitsKHR.html). Otherwise the implementation only supports setting both modes to the same value.
- `independentResolve` is [VK\_TRUE](https://docs.vulkan.org/refpages/latest/refpages/source/VK_TRUE.html) if the implementation supports all combinations of the supported depth and stencil resolve modes, including setting either depth or stencil resolve mode to [VK\_RESOLVE\_MODE\_NONE](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlagBitsKHR.html). An implementation that supports `independentResolve` **must** also support `independentResolveNone`.

If the `VkPhysicalDeviceDepthStencilResolveProperties` structure is included in the `pNext` chain of the [VkPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceProperties2.html) structure passed to [vkGetPhysicalDeviceProperties2](https://docs.vulkan.org/refpages/latest/refpages/source/vkGetPhysicalDeviceProperties2.html), it is filled in with each corresponding implementation-dependent property.

## See Also

[VK\_KHR\_depth\_stencil\_resolve](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_depth_stencil_resolve.html), [VK\_VERSION\_1\_2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_2.html), [VkBool32](https://docs.vulkan.org/refpages/latest/refpages/source/VkBool32.html), [VkResolveModeFlags](https://docs.vulkan.org/refpages/latest/refpages/source/VkResolveModeFlags.html), [VkStructureType](https://docs.vulkan.org/refpages/latest/refpages/source/VkStructureType.html)

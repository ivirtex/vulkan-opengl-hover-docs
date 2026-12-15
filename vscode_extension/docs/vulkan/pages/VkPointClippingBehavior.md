[**VkPointClippingBehavior**](https://docs.vulkan.org/refpages/latest/refpages/source/VkPointClippingBehavior.html) — Enum specifying the point clipping behavior

Possible values of [VkPhysicalDevicePointClippingProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePointClippingProperties.html)::`pointClippingBehavior`, specifying clipping behavior of a point primitive whose vertex lies outside the clip volume, are:

```c
// Provided by VK_VERSION_1_1
typedef enum VkPointClippingBehavior {
    VK_POINT_CLIPPING_BEHAVIOR_ALL_CLIP_PLANES = 0,
    VK_POINT_CLIPPING_BEHAVIOR_USER_CLIP_PLANES_ONLY = 1,
  // Provided by VK_KHR_maintenance2
    VK_POINT_CLIPPING_BEHAVIOR_ALL_CLIP_PLANES_KHR = VK_POINT_CLIPPING_BEHAVIOR_ALL_CLIP_PLANES,
  // Provided by VK_KHR_maintenance2
    VK_POINT_CLIPPING_BEHAVIOR_USER_CLIP_PLANES_ONLY_KHR = VK_POINT_CLIPPING_BEHAVIOR_USER_CLIP_PLANES_ONLY,
} VkPointClippingBehavior;
```

```c
// Provided by VK_KHR_maintenance2
// Equivalent to VkPointClippingBehavior
typedef VkPointClippingBehavior VkPointClippingBehaviorKHR;
```

## Description

- [VK\_POINT\_CLIPPING\_BEHAVIOR\_ALL\_CLIP\_PLANES](https://docs.vulkan.org/refpages/latest/refpages/source/VkPointClippingBehaviorKHR.html) specifies that the primitive is discarded if the vertex lies outside any clip plane, including the planes bounding the view volume.
- [VK\_POINT\_CLIPPING\_BEHAVIOR\_USER\_CLIP\_PLANES\_ONLY](https://docs.vulkan.org/refpages/latest/refpages/source/VkPointClippingBehaviorKHR.html) specifies that the primitive is discarded only if the vertex lies outside any user clip plane.

## See Also

[VK\_KHR\_maintenance2](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_maintenance2.html), [VK\_VERSION\_1\_1](https://docs.vulkan.org/refpages/latest/refpages/source/VK_VERSION_1_1.html), [VkPhysicalDevicePointClippingProperties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDevicePointClippingProperties.html), [VkPhysicalDeviceVulkan11Properties](https://docs.vulkan.org/refpages/latest/refpages/source/VkPhysicalDeviceVulkan11Properties.html)

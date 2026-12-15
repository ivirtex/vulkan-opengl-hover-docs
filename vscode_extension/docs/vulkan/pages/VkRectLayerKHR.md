[**VkRectLayerKHR**](https://docs.vulkan.org/refpages/latest/refpages/source/VkRectLayerKHR.html) — Structure containing a rectangle, including layer, changed by vkQueuePresentKHR for a given VkImage

The `VkRectLayerKHR` structure is defined as:

```c
// Provided by VK_KHR_incremental_present
typedef struct VkRectLayerKHR {
    VkOffset2D offset;
    VkExtent2D extent;
    uint32_t layer;
} VkRectLayerKHR;
```

## Members

- `offset` is the origin of the rectangle, in pixels.
- `extent` is the size of the rectangle, in pixels.
- `layer` is the layer of the image. For images with only one layer, the value of `layer` **must** be 0.

## Description

Some platforms allow the size of a surface to change, and then scale the pixels of the image to fit the surface. `VkRectLayerKHR` specifies pixels of the swapchain’s image(s), which will be constant for the life of the swapchain.

### Valid Usage

- The sum of `offset` and `extent`, after being transformed according to the `preTransform` member of the [VkSwapchainCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateInfoKHR.html) structure, **must** be no greater than the `imageExtent` member of the [VkSwapchainCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateInfoKHR.html) structure passed to [vkCreateSwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateSwapchainKHR.html)
- `layer` **must** be less than the `imageArrayLayers` member of the [VkSwapchainCreateInfoKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkSwapchainCreateInfoKHR.html) structure passed to [vkCreateSwapchainKHR](https://docs.vulkan.org/refpages/latest/refpages/source/vkCreateSwapchainKHR.html)

## See Also

[VK\_KHR\_incremental\_present](https://docs.vulkan.org/refpages/latest/refpages/source/VK_KHR_incremental_present.html), [VkExtent2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkExtent2D.html), [VkOffset2D](https://docs.vulkan.org/refpages/latest/refpages/source/VkOffset2D.html), [VkPresentRegionKHR](https://docs.vulkan.org/refpages/latest/refpages/source/VkPresentRegionKHR.html)

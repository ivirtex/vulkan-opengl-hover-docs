[**VK_IMG_filter_cubic**](https://docs.vulkan.org/refpages/latest/refpages/source/VK_IMG_filter_cubic.html) — device extension

## Description

`VK_IMG_filter_cubic` adds an additional, high quality cubic filtering mode to Vulkan, using a Catmull-Rom bicubic filter. Performing this kind of filtering can be done in a shader by using 16 samples and a number of instructions, but this can be inefficient. The cubic filter mode exposes an optimized high quality texture sampling using fixed texture sampling functionality.

## New Enum Constants

- `VK_IMG_FILTER_CUBIC_EXTENSION_NAME`
- `VK_IMG_FILTER_CUBIC_SPEC_VERSION`
- Extending [VkFilter](https://docs.vulkan.org/refpages/latest/refpages/source/VkFilter.html):

  - [VK\_FILTER\_CUBIC\_IMG](https://docs.vulkan.org/refpages/latest/refpages/source/VkFilter.html)
- Extending [VkFormatFeatureFlagBits](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html):

  - [VK\_FORMAT\_FEATURE\_SAMPLED\_IMAGE\_FILTER\_CUBIC\_BIT\_IMG](https://docs.vulkan.org/refpages/latest/refpages/source/VkFormatFeatureFlagBits.html)

## Example

Creating a sampler with the new filter for both magnification and minification

```c++
    VkSamplerCreateInfo createInfo =
    {
        .sType = VK_STRUCTURE_TYPE_SAMPLER_CREATE_INFO,
        // Other members set to application-desired values
    };

    createInfo.magFilter = VK_FILTER_CUBIC_IMG;
    createInfo.minFilter = VK_FILTER_CUBIC_IMG;

    VkSampler sampler;
    VkResult result = vkCreateSampler(
        device,
        &createInfo,
        &sampler);
```

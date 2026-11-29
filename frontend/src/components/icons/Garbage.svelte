<script lang="ts">
  interface Props {
    color?: string;
    size?: string;
  }

  let { color = "var(--text)", size = "16px" }: Props = $props();
</script>

<svg
  width={size}
  viewBox="0 0 42 48"
  fill="none"
  xmlns="http://www.w3.org/2000/svg"
>
  <path
    d="M12.675 1.65938L12 3H3C1.34062 3 0 4.34062 0 6C0 7.65938 1.34062 9 3 9H39C40.6594 9 42 7.65938 42 6C42 4.34062 40.6594 3 39 3H30L29.325 1.65938C28.8187 0.6375 27.7781 0 26.6438 0H15.3563C14.2219 0 13.1812 0.6375 12.675 1.65938ZM39 12H3L4.9875 43.7812C5.1375 46.1531 7.10625 48 9.47812 48H32.5219C34.8937 48 36.8625 46.1531 37.0125 43.7812L39 12Z"
    fill={color}
  />
</svg>
